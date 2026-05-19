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
			"messages_today":   gorm.Expr("messages_today + 1"),
			"last_message_date": today,
		}).Error
}

func (r *Repository) ResetDailyMessages() error {
	return r.db.Model(&Subscription{}).
		Where("plan = ?", PlanFree).
		Update("messages_today", 0).Error
}

func (r *Repository) GetOrCreate(userID int64) (*Subscription, error) {
	sub, err := r.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if sub != nil {
		return sub, nil
	}

	sub = &Subscription{
		UserID:        userID,
		Plan:          PlanFree,
		MessagesToday: 0,
	}
	if err := r.Create(sub); err != nil {
		return nil, fmt.Errorf("create subscription: %w", err)
	}
	return sub, nil
}