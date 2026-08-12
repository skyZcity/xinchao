package flashcard

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// --- Decks ---

func (r *Repository) ListDecks(language string) ([]Deck, error) {
	var decks []Deck
	q := r.db.Where("is_prebuilt = TRUE OR user_id IS NOT NULL")
	if language != "" {
		q = q.Where("language = ?", language)
	}
	if err := q.Order("sort_order ASC, created_at ASC").Find(&decks).Error; err != nil {
		return nil, fmt.Errorf("list decks: %w", err)
	}
	return decks, nil
}

func (r *Repository) ListDecksByUser(userID int64, language string) ([]Deck, error) {
	var decks []Deck
	q := r.db.Where("is_prebuilt = TRUE OR user_id = ?", userID)
	if language != "" {
		q = q.Where("language = ?", language)
	}
	if err := q.Order("sort_order ASC, created_at ASC").Find(&decks).Error; err != nil {
		return nil, fmt.Errorf("list user decks: %w", err)
	}
	return decks, nil
}

func (r *Repository) GetDeckByID(id int64) (*Deck, error) {
	var deck Deck
	if err := r.db.First(&deck, id).Error; err != nil {
		return nil, fmt.Errorf("get deck: %w", err)
	}
	return &deck, nil
}

func (r *Repository) CreateDeck(deck *Deck) error {
	if err := r.db.Create(deck).Error; err != nil {
		return fmt.Errorf("create deck: %w", err)
	}
	return nil
}

// SeedDeck inserts a deck if it doesn't exist (matched by language + title).
// Returns the existing or newly created deck.
func (r *Repository) SeedDeck(deck *Deck) (*Deck, error) {
	var existing Deck
	err := r.db.Where("language = ? AND title = ? AND is_prebuilt = TRUE", deck.Language, deck.Title).First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("seed deck: %w", err)
	}
	if err := r.db.Create(deck).Error; err != nil {
		return nil, fmt.Errorf("seed deck create: %w", err)
	}
	return deck, nil
}

// --- Cards ---

func (r *Repository) ListCardsByDeck(deckID int64) ([]Card, error) {
	var cards []Card
	if err := r.db.Where("deck_id = ?", deckID).Order("sort_order ASC, id ASC").Find(&cards).Error; err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}
	return cards, nil
}

func (r *Repository) CreateCard(card *Card) error {
	if err := r.db.Create(card).Error; err != nil {
		return fmt.Errorf("create card: %w", err)
	}
	return nil
}

func (r *Repository) CountCardsInDeck(deckID int64) (int64, error) {
	var count int64
	if err := r.db.Model(&Card{}).Where("deck_id = ?", deckID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("count cards: %w", err)
	}
	return count, nil
}

// --- Reviews ---

func (r *Repository) GetDueCards(userID, deckID int64, limit int) ([]ReviewCard, error) {
	var cards []ReviewCard
	if err := r.db.Table("flashcard_cards").
		Select("flashcard_cards.*, flashcard_reviews.ease_factor, flashcard_reviews.interval, flashcard_reviews.repetitions, flashcard_reviews.next_review, flashcard_reviews.last_review").
		Joins("JOIN flashcard_reviews ON flashcard_reviews.card_id = flashcard_cards.id AND flashcard_reviews.user_id = ?", userID).
		Where("flashcard_reviews.deck_id = ? AND flashcard_reviews.next_review <= ?", deckID, time.Now().Format("2006-01-02")).
		Order("flashcard_reviews.next_review ASC").
		Limit(limit).
		Find(&cards).Error; err != nil {
		return nil, fmt.Errorf("get due cards: %w", err)
	}
	return cards, nil
}

func (r *Repository) GetReview(userID, cardID int64) (*Review, error) {
	var review Review
	if err := r.db.Where("user_id = ? AND card_id = ?", userID, cardID).First(&review).Error; err != nil {
		return nil, fmt.Errorf("get review: %w", err)
	}
	return &review, nil
}

// UpsertReview updates an existing review or inserts a new one in a single
// atomic round-trip, keyed by the UNIQUE(user_id, card_id) constraint.
// Prefer this over GetReview + Save, which costs two round-trips and races
// with concurrent reviews of the same card.
func (r *Repository) UpsertReview(review *Review) error {
	return r.db.Raw(
		`INSERT INTO flashcard_reviews
			(user_id, card_id, deck_id, ease_factor, interval, repetitions, next_review, last_review)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, card_id) DO UPDATE SET
			ease_factor  = EXCLUDED.ease_factor,
			interval     = EXCLUDED.interval,
			repetitions  = EXCLUDED.repetitions,
			next_review  = EXCLUDED.next_review,
			last_review  = EXCLUDED.last_review`,
		review.UserID, review.CardID, review.DeckID,
		review.EaseFactor, review.Interval, review.Repetitions,
		review.NextReview.Truncate(24*time.Hour),
		review.LastReview,
	).Error
}

// ResetUserProgress deletes all flashcard review records for a user,
// resetting their SRS progress to zero across all decks.
func (r *Repository) ResetUserProgress(userID int64) error {
	return r.db.Where("user_id = ?", userID).Delete(&Review{}).Error
}

// EnsureReviewsForDeck creates review rows for every card in the deck that the
// user has not yet reviewed. It does this in two round-trips (find missing
// card_ids via LEFT JOIN, then bulk insert) instead of one SELECT + one INSERT
// per card (N*2 round-trips for an N-card deck).
func (r *Repository) EnsureReviewsForDeck(userID, deckID int64) (int, error) {
	// Find cards in this deck that have no review row for this user.
	var missing []int64
	if err := r.db.Table("flashcard_cards").
		Select("flashcard_cards.id").
		Joins("LEFT JOIN flashcard_reviews ON flashcard_reviews.card_id = flashcard_cards.id AND flashcard_reviews.user_id = ?", userID).
		Where("flashcard_cards.deck_id = ? AND flashcard_reviews.id IS NULL", deckID).
		Pluck("id", &missing).Error; err != nil {
		return 0, fmt.Errorf("find missing reviews: %w", err)
	}
	if len(missing) == 0 {
		return 0, nil
	}

	today := time.Now().Truncate(24 * time.Hour)
	// Build a single multi-row INSERT.
	query := "INSERT INTO flashcard_reviews (user_id, card_id, deck_id, ease_factor, interval, repetitions, next_review) VALUES "
	args := make([]interface{}, 0, len(missing)*6)
	for i, cardID := range missing {
		if i > 0 {
			query += ", "
		}
		query += "(?, ?, ?, 2.5, 0, 0, ?)"
		args = append(args, userID, cardID, deckID, today)
	}

	if err := r.db.Exec(query, args...).Error; err != nil {
		return 0, fmt.Errorf("bulk create reviews: %w", err)
	}
	return len(missing), nil
}

// GetDeckStats returns review statistics for a user's deck. Total cards comes
// from the cards table; learned/due/new are aggregated from reviews in a
// single query instead of three separate COUNT round-trips.
func (r *Repository) GetDeckStats(userID, deckID int64) (*DeckStats, error) {
	var stats DeckStats
	stats.DeckID = deckID

	total, err := r.CountCardsInDeck(deckID)
	if err != nil {
		return nil, err
	}
	stats.TotalCards = int(total)

	// Single-row aggregate: learned = reviewed at least once, due = next_review
	// has passed, new = never reviewed (derived).
	type counts struct {
		Learned int
		Due     int
	}
	var c counts
	row := r.db.Model(&Review{}).
		Where("user_id = ? AND deck_id = ?", userID, deckID).
		Select("COUNT(*) FILTER (WHERE repetitions > 0) AS learned, COUNT(*) FILTER (WHERE next_review <= ?) AS due", time.Now().Format("2006-01-02")).
		Row()
	if err := row.Scan(&c.Learned, &c.Due); err != nil {
		// Fallback to zero on scan error rather than failing the whole stats call.
		c = counts{}
	}
	stats.LearnedCards = c.Learned
	stats.DueCards = c.Due
	stats.NewCards = stats.TotalCards - c.Learned

	return &stats, nil
}

// --- Seeding ---

// SeedCard inserts a card if it doesn't exist (matched by deck_id + front_text).
func (r *Repository) SeedCard(card *Card) error {
	var existing Card
	err := r.db.Where("deck_id = ? AND front_text = ?", card.DeckID, card.FrontText).First(&existing).Error
	if err == nil {
		return nil // already exists
	}
	if err != gorm.ErrRecordNotFound {
		return fmt.Errorf("seed card: %w", err)
	}
	return r.db.Create(card).Error
}
