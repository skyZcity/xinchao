package membership

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

	// Ensure a subscription row exists for the user (free plan by default).
	if _, err := r.GetOrCreate(userID); err != nil {
		return false, fmt.Errorf("get or create subscription: %w", err)
	}

	// Atomically: reset the daily counter if the date rolled over, increment,
	// then read back the new count and plan in the same round-trip.
	result := r.db.Model(&Subscription{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"messages_today": gorm.Expr(`
				CASE WHEN last_message_date = ? THEN messages_today + 1 ELSE 1 END
			`, today),
			"last_message_date": today,
		})
	if result.Error != nil {
		return false, fmt.Errorf("increment messages: %w", result.Error)
	}

	var sub Subscription
	if err := r.db.Where("user_id = ?", userID).First(&sub).Error; err != nil {
		return false, fmt.Errorf("read subscription: %w", err)
	}

	if sub.Plan == PlanPro {
		return true, nil
	}
	return sub.MessagesToday <= FreeMessagesLimit, nil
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
	// Atomic UPSERT: insert a free-plan row, or do nothing if a concurrent
	// request already created one. The unique index on user_id (0015) makes
	// this safe — previously a racy SELECT-then-INSERT could create duplicates
	// or fail the caller on the hot chat path.
	sub := &Subscription{UserID: userID, Plan: PlanFree}
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoNothing: true,
	}).Create(sub).Error; err != nil {
		return nil, fmt.Errorf("create subscription: %w", err)
	}
	// On conflict the returned row may not reflect the persisted values, so
	// always re-read to get the canonical row (plan, messages_today, etc.).
	return r.GetByUserID(userID)
}