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

// IncrementCumulative bumps one of the all-time cumulative counters
// (total_messages_all / total_convs_all / total_vocab_all) by one. These are
// maintained alongside the daily counters so total-stats lookups are O(1)
// reads off the subscription row instead of SUM(...) over learning_stats.
func (r *Repository) IncrementCumulative(userID int64, field string) error {
	valid := map[string]bool{
		"total_messages_all": true,
		"total_convs_all":    true,
		"total_vocab_all":    true,
	}
	if !valid[field] {
		return fmt.Errorf("invalid cumulative field %q", field)
	}
	return r.db.Model(&Subscription{}).
		Where("user_id = ?", userID).
		Update(field, gorm.Expr(field+" + 1")).Error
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
			last_message_date = ?
		RETURNING plan, messages_today
	`, userID, today, today, today).Scan(&result).Error; err != nil {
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
		          total_vocab_all, created_at
	`, userID).Scan(&sub).Error; err != nil {
		return nil, fmt.Errorf("upsert subscription: %w", err)
	}
	return &sub, nil
}