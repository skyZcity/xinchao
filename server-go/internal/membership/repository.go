package membership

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

func (r *Repository) GetByUserID(userID int64) (*Subscription, error) {
	var sub Subscription
	err := r.db.Where("user_id = ?", userID).First(&sub).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}
	return &sub, nil
}

func (r *Repository) Create(sub *Subscription) error {
	return r.db.Create(sub).Error
}

func (r *Repository) Update(sub *Subscription) error {
	return r.db.Save(sub).Error
}

func (r *Repository) IncrementMessages(userID int64) error {
	today := time.Now().Truncate(24 * time.Hour)
	return r.db.Model(&Subscription{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"messages_today":     gorm.Expr("messages_today + 1"),
			"last_message_date":  today,
			"total_messages_all": gorm.Expr("total_messages_all + 1"),
		}).Error
}

// IncrementCumulative bumps one of the all-time cumulative counters maintained
// on the subscription row by one. These are maintained alongside the daily
// counters so total-stats lookups are O(1) reads off the subscription row
// instead of SUM(...) over learning_stats. The whitelist keeps the interpolated
// column identifier safe.
func (r *Repository) IncrementCumulative(userID int64, field string) error {
	valid := map[string]bool{
		"total_messages_all":   true,
		"total_convs_all":      true,
		"total_vocab_all":      true,
		"total_cards_reviewed":  true,
		"total_grammar_points":  true,
		"total_decks_completed": true,
	}
	if !valid[field] {
		return fmt.Errorf("invalid cumulative field %q", field)
	}
	return r.db.Model(&Subscription{}).
		Where("user_id = ?", userID).
		Update(field, gorm.Expr(field+" + 1")).Error
}

// SetAlphabetCompleted marks the user as having completed the given language's
// alphabet/phonetics (vi or ja). Idempotent — already-true stays true.
func (r *Repository) SetAlphabetCompleted(userID int64, lang string) error {
	col := ""
	switch lang {
	case "vi":
		col = "alphabet_completed_vi"
	case "ja":
		col = "alphabet_completed_ja"
	default:
		return fmt.Errorf("unsupported alphabet language %q", lang)
	}
	return r.db.Model(&Subscription{}).
		Where("user_id = ?", userID).
		Update(col, true).Error
}

// LearnGrammarPoint records that the user has studied a grammar point. The
// (user_id, grammar_id) pair is unique, so re-studying the same point is a
// no-op. When a genuinely new point is recorded, the user's distinct
// total_grammar_points counter is bumped in the same transaction.
func (r *Repository) LearnGrammarPoint(userID int64, grammarID string) error {
	tx := r.db.Begin()
	var inserted bool
	// INSERT ... ON CONFLICT DO NOTHING returns rows_affected=1 only when a
	// new row was actually inserted (not when the conflict was hit).
	res := tx.Raw(`
		INSERT INTO user_grammar_progress (user_id, grammar_id)
		VALUES (?, ?)
		ON CONFLICT (user_id, grammar_id) DO NOTHING
	`, userID, grammarID)
	if res.Error != nil {
		tx.Rollback()
		return fmt.Errorf("insert grammar progress: %w", res.Error)
	}
	inserted = res.RowsAffected > 0
	if inserted {
		if err := tx.Model(&Subscription{}).
			Where("user_id = ?", userID).
			Update("total_grammar_points", gorm.Expr("total_grammar_points + 1")).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("increment grammar points: %w", err)
		}
	}
	return tx.Commit().Error
}

// CompleteDeck records that the user has reviewed every card in a deck at
// least once. The (user_id, deck_id) pair is unique, so a deck is counted
// toward total_decks_completed exactly once.
func (r *Repository) CompleteDeck(userID, deckID int64) error {
	tx := r.db.Begin()
	var inserted bool
	res := tx.Raw(`
		INSERT INTO user_deck_completions (user_id, deck_id)
		VALUES (?, ?)
		ON CONFLICT (user_id, deck_id) DO NOTHING
	`, userID, deckID)
	if res.Error != nil {
		tx.Rollback()
		return fmt.Errorf("insert deck completion: %w", res.Error)
	}
	inserted = res.RowsAffected > 0
	if inserted {
		if err := tx.Model(&Subscription{}).
			Where("user_id = ?", userID).
			Update("total_decks_completed", gorm.Expr("total_decks_completed + 1")).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("increment decks completed: %w", err)
		}
	}
	return tx.Commit().Error
}

// IncrementAndCheckMessage atomically increments the user's daily message count
// and reports whether the message is within their plan limit. This collapses
// the former check-then-increment pair (two round-trips with a race window)
// into a single UPSERT. Returns (allowed, error).
func (r *Repository) IncrementAndCheckMessage(userID int64) (bool, error) {
	today := time.Now().Truncate(24 * time.Hour)

	// Single round-trip UPSERT: insert a free-plan row for new users, or
	// increment the daily counter for existing users (resetting when the date
	// rolls over). The RETURNING clause gives us plan + messages_today without
	// a follow-up SELECT. Previously this was GetOrCreate (1-2 RTs) + UPDATE
	// (1 RT) + SELECT (1 RT) = 3-4 round-trips on the hot chat path.
	// total_messages_all is bumped alongside messages_today so the all-time
	// counter (used by the message_100 / message_500 achievement badges) stays
	// accurate without a separate round-trip.
	type subResult struct {
		Plan          string
		MessagesToday int
	}
	var result subResult
	if err := r.db.Raw(`
		INSERT INTO subscriptions (user_id, plan, messages_today, last_message_date)
		VALUES (?, 'free', 1, ?)
		ON CONFLICT (user_id) DO UPDATE SET
			messages_today = CASE WHEN subscriptions.last_message_date = ?
				THEN subscriptions.messages_today + 1 ELSE 1 END,
			last_message_date = ?,
			total_messages_all = subscriptions.total_messages_all + 1
		RETURNING plan, messages_today
	`, userID, today, today, today, today).Scan(&result).Error; err != nil {
		return false, fmt.Errorf("increment messages: %w", err)
	}

	if result.Plan == PlanPro {
		return true, nil
	}
	return result.MessagesToday <= FreeMessagesLimit, nil
}

func (r *Repository) ResetDailyMessages() error {
	return r.db.Model(&Subscription{}).
		Where("plan = ?", PlanFree).
		Update("messages_today", 0).Error
}

// GetCumulativeTotals returns the all-time cumulative counters maintained on
// the subscription row. Falls back to zero values if no row exists.
func (r *Repository) GetCumulativeTotals(userID int64) (msgs, convs, vocab int64, err error) {
	sub, err := r.GetByUserID(userID)
	if err != nil {
		return 0, 0, 0, err
	}
	if sub == nil {
		return 0, 0, 0, nil
	}
	return sub.TotalMessagesAll, sub.TotalConvsAll, sub.TotalVocabAll, nil
}

// CumulativeStats holds every all-time counter maintained on the subscription
// row, including the beginner-learning counters used by gamification
// achievement checks.
type CumulativeStats struct {
	TotalConversations   int64
	TotalMessages        int64
	TotalVocabulary      int64
	TotalCardsReviewed   int64
	TotalGrammarPoints   int64
	TotalDecksCompleted  int64
	AlphabetCompletedVI  bool
	AlphabetCompletedJA  bool
}

// GetAllCumulativeStats returns every cumulative counter for the user in a
// single subscription-row read. Zero values are returned when no row exists.
func (r *Repository) GetAllCumulativeStats(userID int64) (CumulativeStats, error) {
	sub, err := r.GetByUserID(userID)
	if err != nil {
		return CumulativeStats{}, err
	}
	if sub == nil {
		return CumulativeStats{}, nil
	}
	return CumulativeStats{
		TotalConversations:  sub.TotalConvsAll,
		TotalMessages:       sub.TotalMessagesAll,
		TotalVocabulary:     sub.TotalVocabAll,
		TotalCardsReviewed:  sub.TotalCardsReviewed,
		TotalGrammarPoints:  sub.TotalGrammarPoints,
		TotalDecksCompleted: sub.TotalDecksCompleted,
		AlphabetCompletedVI: sub.AlphabetCompletedVI,
		AlphabetCompletedJA: sub.AlphabetCompletedJA,
	}, nil
}

func (r *Repository) GetOrCreate(userID int64) (*Subscription, error) {
	// Single round-trip UPSERT: insert a free-plan row for new users, or touch
	// the existing row (RETURNING gives us the canonical values either way).
	// Previously this was INSERT ... DO NOTHING (1 RT) + SELECT (1 RT) = 2
	// round-trips for the common case where the row already exists.
	var sub Subscription
	if err := r.db.Raw(`
		INSERT INTO subscriptions (user_id, plan, updated_at)
		VALUES (?, 'free', NOW())
		ON CONFLICT (user_id) DO UPDATE SET updated_at = NOW()
		RETURNING id, user_id, plan, messages_today, last_message_date,
		          expired_at, total_messages_all, total_convs_all,
		          total_vocab_all, total_cards_reviewed, total_grammar_points,
		          total_decks_completed, alphabet_completed_vi, alphabet_completed_ja,
		          created_at
	`, userID).Scan(&sub).Error; err != nil {
		return nil, fmt.Errorf("upsert subscription: %w", err)
	}
	return &sub, nil
}