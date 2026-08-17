package grammar

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// GrammarReview tracks a user's SM-2 spaced-repetition state for one grammar
// point. Mirrors flashcard_reviews but keyed by grammar_id (string) instead
// of card_id (BIGINT).
type GrammarReview struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	UserID      int64     `gorm:"not null" json:"user_id"`
	GrammarID   string    `gorm:"size:100;not null" json:"grammar_id"`
	EaseFactor  float64   `gorm:"not null;default:2.5" json:"ease_factor"`
	Interval    int       `gorm:"not null;default:0" json:"interval"`
	Repetitions int       `gorm:"not null;default:0" json:"repetitions"`
	NextReview  time.Time `gorm:"type:date;not null;default:current_date" json:"next_review"`
	LastReview  time.Time `json:"last_review"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (GrammarReview) TableName() string { return "grammar_reviews" }

// Repository provides database access for grammar SRS reviews.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// GetDue returns grammar points due for review for a user on or before the
// given date, ordered by next_review ASC (most overdue first).
func (r *Repository) GetDue(userID int64, limit int, before time.Time) ([]GrammarReview, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var reviews []GrammarReview
	q := r.db.Where("user_id = ? AND next_review <= ?", before).
		Order("next_review ASC").
		Limit(limit)
	if err := q.Find(&reviews).Error; err != nil {
		return nil, fmt.Errorf("get due grammar reviews: %w", err)
	}
	return reviews, nil
}

// GetReview returns the review state for a specific (user, grammar) pair, or
// gorm.ErrRecordNotFound if the user has never reviewed this grammar point.
func (r *Repository) GetReview(userID int64, grammarID string) (*GrammarReview, error) {
	var review GrammarReview
	if err := r.db.Where("user_id = ? AND grammar_id = ?", userID, grammarID).
		First(&review).Error; err != nil {
		return nil, fmt.Errorf("get grammar review: %w", err)
	}
	return &review, nil
}

// SubmitReview atomically reads the current SRS state for (user_id, grammar_id),
// applies the SM-2 scheduling formula with the supplied review quality, and
// upserts the updated row — all in a single round-trip.
//
// If no review row exists yet, SM-2 defaults (ease=2.5, interval=0, reps=0)
// are used so the first review of a fresh grammar point still lands correctly.
func (r *Repository) SubmitReview(userID int64, grammarID string, quality int, now time.Time) error {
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
			FROM grammar_reviews
			WHERE user_id = ? AND grammar_id = ?
		),
		vals AS (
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
		INSERT INTO grammar_reviews
			(user_id, grammar_id, ease_factor, interval, repetitions, next_review, last_review)
		SELECT ?, ?, n.ease_factor, n.interval, n.repetitions,
			? + (n.interval || ' days')::interval, ?
		FROM new n
		ON CONFLICT (user_id, grammar_id) DO UPDATE SET
			ease_factor  = EXCLUDED.ease_factor,
			interval     = EXCLUDED.interval,
			repetitions  = EXCLUDED.repetitions,
			next_review  = EXCLUDED.next_review,
			last_review  = EXCLUDED.last_review
	`, userID, grammarID, quality, quality, quality, quality, quality,
		userID, grammarID, today, today).Error
}

// HasReview reports whether the user has ever reviewed the given grammar point.
func (r *Repository) HasReview(userID int64, grammarID string) (bool, error) {
	var count int64
	err := r.db.Model(&GrammarReview{}).
		Where("user_id = ? AND grammar_id = ?", userID, grammarID).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("check grammar review exists: %w", err)
	}
	return count > 0, nil
}

// CountReviewedByLang returns the number of distinct grammar points the user
// has reviewed (i.e. has a grammar_reviews row for) in the given language.
// Grammar IDs are prefixed with the language code (e.g. "vi-…"), so we filter
// with a LIKE predicate rather than a separate language column.
func (r *Repository) CountReviewedByLang(userID int64, lang string) (int64, error) {
	var count int64
	err := r.db.Model(&GrammarReview{}).
		Where("user_id = ? AND grammar_id LIKE ?", userID, lang+"-%").
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count grammar reviews by lang: %w", err)
	}
	return count, nil
}

// DueCount returns the number of grammar points due for review for a user
// (next_review <= today). Used by the learn-path "today todo" aggregator.
func (r *Repository) DueCount(userID int64) (int64, error) {
	var count int64
	err := r.db.Model(&GrammarReview{}).
		Where("user_id = ? AND next_review <= ?", userID, time.Now().Format("2006-01-02")).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count grammar due: %w", err)
	}
	return count, nil
}
