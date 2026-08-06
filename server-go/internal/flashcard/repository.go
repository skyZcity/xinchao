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

func (r *Repository) UpsertReview(review *Review) error {
	existing, err := r.GetReview(review.UserID, review.CardID)
	if err != nil && err != gorm.ErrRecordNotFound {
		return fmt.Errorf("upsert review: %w", err)
	}
	if existing != nil {
		review.ID = existing.ID
	}
	if err := r.db.Save(review).Error; err != nil {
		return fmt.Errorf("upsert review save: %w", err)
	}
	return nil
}

// CreateReviewForCard creates an initial review entry for a new card.
func (r *Repository) CreateReviewForCard(userID, cardID, deckID int64) error {
	review := &Review{
		UserID:     userID,
		CardID:     cardID,
		DeckID:     deckID,
		EaseFactor: 2.5,
		Interval:   0,
		Repetitions: 0,
		NextReview: time.Now().Truncate(24 * time.Hour),
	}
	return r.db.Create(review).Error
}

// ResetUserProgress deletes all flashcard review records for a user,
// resetting their SRS progress to zero across all decks.
func (r *Repository) ResetUserProgress(userID int64) error {
	return r.db.Where("user_id = ?", userID).Delete(&Review{}).Error
}

// EnsureReviewsForDeck ensures every card in a deck has a review entry for the user.
func (r *Repository) EnsureReviewsForDeck(userID, deckID int64) (int, error) {
	cards, err := r.ListCardsByDeck(deckID)
	if err != nil {
		return 0, err
	}
	created := 0
	for _, card := range cards {
		_, err := r.GetReview(userID, card.ID)
		if err == gorm.ErrRecordNotFound {
			if createErr := r.CreateReviewForCard(userID, card.ID, deckID); createErr != nil {
				return created, createErr
			}
			created++
		}
	}
	return created, nil
}

// GetDeckStats returns review statistics for a user's deck.
func (r *Repository) GetDeckStats(userID, deckID int64) (*DeckStats, error) {
	var stats DeckStats
	stats.DeckID = deckID

	total, err := r.CountCardsInDeck(deckID)
	if err != nil {
		return nil, err
	}
	stats.TotalCards = int(total)

	var learned int64
	r.db.Model(&Review{}).Where("user_id = ? AND deck_id = ? AND repetitions > 0", userID, deckID).Count(&learned)
	stats.LearnedCards = int(learned)

	var due int64
	r.db.Model(&Review{}).Where("user_id = ? AND deck_id = ? AND next_review <= ?", userID, deckID, time.Now().Format("2006-01-02")).Count(&due)
	stats.DueCards = int(due)

	stats.NewCards = stats.TotalCards - int(learned)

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
