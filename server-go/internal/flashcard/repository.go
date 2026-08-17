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

// SeedDeck inserts a deck if it doesn't exist (matched by language + title for
// prebuilt decks). A single INSERT ... ON CONFLICT DO NOTHING replaces the
// previous SELECT-then-INSERT (two round-trips with a race window). Migration
// 0019 adds the partial unique index (language, title) WHERE is_prebuilt=TRUE
// that the ON CONFLICT target relies on; user-created decks are not constrained
// since users may create multiple decks with the same title.
func (r *Repository) SeedDeck(deck *Deck) (*Deck, error) {
	if !deck.IsPrebuilt {
		// User-created decks have no uniqueness constraint — fall back to
		// a plain insert.
		if err := r.db.Create(deck).Error; err != nil {
			return nil, fmt.Errorf("seed deck create: %w", err)
		}
		return deck, nil
	}
	// Prebuilt decks: upsert by (language, title), returning the canonical row
	// (existing or newly inserted) so SeedPrebuiltDecks gets a valid deck ID.
	var existing Deck
	err := r.db.Raw(`
		INSERT INTO flashcard_decks (language, title, description, is_prebuilt, sort_order)
		VALUES (?, ?, ?, TRUE, ?)
		ON CONFLICT (language, title) WHERE (is_prebuilt = TRUE) DO NOTHING
		RETURNING id, language, title
	`, deck.Language, deck.Title, deck.Description, deck.SortOrder).Scan(&existing).Error
	if err == nil {
		// Successfully inserted — fill in the rest of the struct for the caller.
		deck.ID = existing.ID
		return deck, nil
	}
	// Insert was a no-op (row already existed) — look up the canonical row.
	err = r.db.Where("language = ? AND title = ? AND is_prebuilt = TRUE", deck.Language, deck.Title).First(&existing).Error
	if err != nil {
		return nil, fmt.Errorf("seed deck: %w", err)
	}
	return &existing, nil
}

// --- Cards ---

func (r *Repository) ListCardsByDeck(deckID int64, limit, offset int) ([]Card, error) {
	var cards []Card
	q := r.db.Where("deck_id = ?", deckID).Order("sort_order ASC, id ASC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if offset > 0 {
		q = q.Offset(offset)
	}
	if err := q.Find(&cards).Error; err != nil {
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

// SubmitReview atomically reads the current SRS state for (user_id, card_id),
// applies the SM-2 scheduling formula with the supplied review quality, and
// upserts the updated row — all in a single round-trip. This replaces the
// previous GetReview (SELECT) + UpsertReview (UPSERT) two-step sequence,
// cutting latency in half and closing the read-modify-write race window.
//
// The SM-2 logic mirrors flashcard.SM2Schedule, inlined into SQL so the read
// and write happen under the same statement. If no review row exists yet,
// SM-2 defaults (ease=2.5, interval=0, reps=0) are used so the first review
// of a fresh card still lands correctly.
func (r *Repository) SubmitReview(userID, cardID, deckID int64, quality int, now time.Time) error {
	if quality < 0 {
		quality = 0
	}
	if quality > 5 {
		quality = 5
	}
	today := now.Truncate(24 * time.Hour)
	return r.db.Raw(`
		WITH current AS (
			SELECT ease_factor, interval, repetitions
			FROM flashcard_reviews
			WHERE user_id = ? AND card_id = ?
		),
		vals AS (
			-- Always emit exactly one row: the existing state, or SM-2 defaults
			-- when this card has never been reviewed (LEFT JOIN with a dummy row).
			SELECT
				COALESCE(c.ease_factor, 2.5) AS ease_factor,
				COALESCE(c.interval, 0)      AS interval,
				COALESCE(c.repetitions, 0)   AS repetitions
			FROM (SELECT 1) AS dummy
			LEFT JOIN current c ON true
		),
		new AS (
			SELECT
				GREATEST(1.3,
					CASE WHEN ? < 3
						THEN ease_factor - 0.2
						ELSE ease_factor + (0.1 - (5.0 - ?) * (0.08 + (5.0 - ?) * 0.02))
					END
				) AS ease_factor,
				CASE WHEN ? < 3
					THEN 1
					ELSE CASE repetitions
						WHEN 0 THEN 1
						WHEN 1 THEN 6
						ELSE GREATEST(1, ROUND(ease_factor * interval::numeric))
					END
				END AS interval,
				CASE WHEN ? < 3 THEN 0 ELSE repetitions + 1 END AS repetitions
			FROM vals
		)
		INSERT INTO flashcard_reviews
			(user_id, card_id, deck_id, ease_factor, interval, repetitions, next_review, last_review)
		SELECT ?, ?, ?, n.ease_factor, n.interval, n.repetitions,
			? + (n.interval || ' days')::interval, ?
		FROM new n
		ON CONFLICT (user_id, card_id) DO UPDATE SET
			ease_factor  = EXCLUDED.ease_factor,
			interval     = EXCLUDED.interval,
			repetitions  = EXCLUDED.repetitions,
			next_review  = EXCLUDED.next_review,
			last_review  = EXCLUDED.last_review
	`, userID, cardID, quality, quality, quality, quality, quality,
		userID, cardID, deckID, today, today).Error
}

// ResetUserProgress deletes all flashcard review records for a user,
// resetting their SRS progress to zero across all decks.
func (r *Repository) ResetUserProgress(userID int64) error {
	return r.db.Where("user_id = ?", userID).Delete(&Review{}).Error
}

// EnsureReviewsForDeck creates review rows for every card in the deck that the
// user has not yet reviewed. It does this in a single round-trip via
// INSERT ... SELECT ... ON CONFLICT DO NOTHING, replacing the previous
// two-step approach (SELECT missing card_ids via LEFT JOIN, then bulk insert).
func (r *Repository) EnsureReviewsForDeck(userID, deckID int64) (int, error) {
	today := time.Now().Truncate(24 * time.Hour)
	// Insert a review row for every card in the deck that has no existing
	// review for this user. The UNIQUE(user_id, card_id) constraint turns
	// duplicates into no-ops, so the LEFT JOIN filter is unnecessary — the
	// conflict resolution handles dedup in the same statement.
	result := r.db.Raw(`
		INSERT INTO flashcard_reviews
			(user_id, card_id, deck_id, ease_factor, interval, repetitions, next_review)
		SELECT ?, flashcard_cards.id, ?, 2.5, 0, 0, ?
		FROM flashcard_cards
		WHERE flashcard_cards.deck_id = ?
		ON CONFLICT (user_id, card_id) DO NOTHING
	`, userID, deckID, today, deckID)
	if result.Error != nil {
		return 0, fmt.Errorf("bulk create reviews: %w", result.Error)
	}
	return int(result.RowsAffected), nil
}

// BatchDeckStats returns per-deck review statistics for multiple decks in two
// queries (one for total cards per deck, one for learned/due per deck),
// replacing the N*(1+2) round-trips of calling GetDeckStats once per deck.
// Deck IDs with no cards or no reviews get zero-valued stats entries.
func (r *Repository) BatchDeckStats(userID int64, deckIDs []int64) (map[int64]DeckStats, error) {
	stats := make(map[int64]DeckStats, len(deckIDs))
	for _, id := range deckIDs {
		stats[id] = DeckStats{DeckID: id}
	}
	if len(deckIDs) == 0 {
		return stats, nil
	}

	// Total cards per deck in a single grouped query.
	type cardCount struct {
		DeckID int64
		Count  int
	}
	var counts []cardCount
	if err := r.db.Model(&Card{}).
		Select("deck_id, COUNT(*) AS count").
		Where("deck_id IN ?", deckIDs).
		Group("deck_id").
		Scan(&counts).Error; err != nil {
		return nil, fmt.Errorf("batch count cards: %w", err)
	}
	for _, cc := range counts {
		s := stats[cc.DeckID]
		s.TotalCards = cc.Count
		stats[cc.DeckID] = s
	}

	// Learned (repetitions > 0) and due (next_review <= today) per deck,
	// aggregated in one grouped row scan.
	type reviewCounts struct {
		DeckID  int64
		Learned int
		Due     int
	}
	var rcs []reviewCounts
	if err := r.db.Model(&Review{}).
		Select("deck_id, COUNT(*) FILTER (WHERE repetitions > 0) AS learned, COUNT(*) FILTER (WHERE next_review <= ?) AS due", time.Now().Format("2006-01-02")).
		Where("user_id = ? AND deck_id IN ?", userID, deckIDs).
		Group("deck_id").
		Scan(&rcs).Error; err != nil {
		// Non-fatal: leave learned/due at zero so a bad aggregate doesn't
		// wipe out the total-cards data we already collected.
	} else {
		for _, rc := range rcs {
			s := stats[rc.DeckID]
			s.LearnedCards = rc.Learned
			s.DueCards = rc.Due
			s.NewCards = s.TotalCards - rc.Learned
			stats[rc.DeckID] = s
		}
	}

	return stats, nil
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

// DeckCompleteCheck reports whether every card in the deck has been reviewed
// at least once by the user (repetitions > 0). Called after each SubmitReview
// to detect the moment a deck becomes fully learned so the deck_complete_*
// achievement can fire exactly once.
func (r *Repository) DeckCompleteCheck(userID, deckID int64) (bool, error) {
	var total, learned int64
	if err := r.db.Model(&Card{}).
		Where("deck_id = ?", deckID).
		Count(&total).Error; err != nil {
		return false, fmt.Errorf("count deck cards: %w", err)
	}
	if total == 0 {
		return false, nil
	}
	if err := r.db.Model(&Review{}).
		Where("user_id = ? AND deck_id = ? AND repetitions > 0", userID, deckID).
		Count(&learned).Error; err != nil {
		return false, fmt.Errorf("count learned cards: %w", err)
	}
	return learned >= total, nil
}

// --- Seeding ---

// SeedCard inserts a card if it doesn't exist (matched by deck_id + front_text).
// A single INSERT ... ON CONFLICT DO NOTHING replaces the previous
// SELECT-then-INSERT (two round-trips with a race window between the check
// and the write). Migration 0018 adds the unique index (deck_id, front_text)
// that the ON CONFLICT target relies on.
func (r *Repository) SeedCard(card *Card) error {
	return r.db.Raw(`
		INSERT INTO flashcard_cards
			(deck_id, front_text, back_text, pronunciation, ipa, furigana,
			 pinyin, example_sentence, example_translation, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (deck_id, front_text) DO NOTHING
	`, card.DeckID, card.FrontText, card.BackText, card.Pronunciation,
		card.IPA, card.Furigana, card.Pinyin, card.ExampleSentence,
		card.ExampleTranslation, card.SortOrder).Error
}

// BatchSeedCards inserts multiple cards in a single multi-row
// INSERT ... ON CONFLICT DO NOTHING, replacing N individual round-trips
// (one per card) on the vocabulary-import and prebuilt-deck-seed paths.
func (r *Repository) BatchSeedCards(cards []*Card) error {
	if len(cards) == 0 {
		return nil
	}
	const cols = "(deck_id, front_text, back_text, pronunciation, ipa, furigana, pinyin, example_sentence, example_translation, sort_order)"
	rows := make([]string, 0, len(cards))
	args := make([]interface{}, 0, len(cards)*10)
	for _, c := range cards {
		rows = append(rows, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
		args = append(args, c.DeckID, c.FrontText, c.BackText, c.Pronunciation,
			c.IPA, c.Furigana, c.Pinyin, c.ExampleSentence,
			c.ExampleTranslation, c.SortOrder)
	}
	return r.db.Raw(
		`INSERT INTO flashcard_cards `+cols+` VALUES `+
			joinStrings(rows, ", ")+" ON CONFLICT (deck_id, front_text) DO NOTHING",
		args...,
	).Error
}

// joinStrings is a tiny helper to avoid importing strings for a single use.
func joinStrings(ss []string, sep string) string {
	if len(ss) == 0 {
		return ""
	}
	out := ss[0]
	for _, s := range ss[1:] {
		out += sep + s
	}
	return out
}
