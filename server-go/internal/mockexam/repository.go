package mockexam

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

// CreateSession persists a new exam session and returns it with its ID.
func (r *Repository) CreateSession(s *ExamSession) error {
	if err := r.db.Create(s).Error; err != nil {
		return fmt.Errorf("create exam session: %w", err)
	}
	return nil
}

// GetSession returns a session by id, or gorm.ErrRecordNotFound.
func (r *Repository) GetSession(id int64) (*ExamSession, error) {
	var s ExamSession
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, fmt.Errorf("get exam session: %w", err)
	}
	return &s, nil
}

// CompleteSession marks a session submitted, populating score fields.
func (r *Repository) CompleteSession(id int64, correctCount, totalQuestions int, sectionScores map[string]string) error {
	now := time.Now()
	return r.db.Model(&ExamSession{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"correct_count":  correctCount,
			"total_questions": totalQuestions,
			"section_scores": sectionScores,
			"submitted_at":   now,
			"status":         "completed",
		}).Error
}

// SaveWrongAnswers bulk-inserts the wrong answers for a session.
func (r *Repository) SaveWrongAnswers(wrongs []WrongAnswer) error {
	if len(wrongs) == 0 {
		return nil
	}
	return r.db.Create(wrongs).Error
}

// ListWrongAnswers returns the user's accumulated wrong answers across all
// sessions, most recent first, for rendering the 错题本 view.
func (r *Repository) ListWrongAnswers(userID int64, limit int) ([]WrongAnswer, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var ws []WrongAnswer
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&ws).Error; err != nil {
		return nil, fmt.Errorf("list wrong answers: %w", err)
	}
	return ws, nil
}

// ListSessions returns the user's past exam sessions, most recent first.
func (r *Repository) ListSessions(userID int64, limit int) ([]ExamSession, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	var ss []ExamSession
	if err := r.db.Where("user_id = ?", userID).
		Order("submitted_at DESC").
		Limit(limit).
		Find(&ss).Error; err != nil {
		return nil, fmt.Errorf("list exam sessions: %w", err)
	}
	return ss, nil
}
