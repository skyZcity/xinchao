package mockexam

import "time"

// ExamSession is one attempt at a mock exam.
type ExamSession struct {
	ID             int64             `gorm:"primaryKey" json:"id"`
	UserID         int64             `gorm:"not null" json:"user_id"`
	ExamType       string            `gorm:"size:20;not null" json:"exam_type"` // "jlpt" | "vstep"
	Level          string            `gorm:"size:10;not null" json:"level"`     // "N5" | "N4" | "A2" | "B1"
	Language       string            `gorm:"size:2;not null" json:"language"`
	TotalQuestions int               `gorm:"not null;default:0" json:"total_questions"`
	CorrectCount   int               `gorm:"not null;default:0" json:"correct_count"`
	StartedAt      time.Time         `gorm:"not null;default:now" json:"started_at"`
	SubmittedAt    *time.Time        `json:"submitted_at"`
	SectionScores  map[string]string `gorm:"type:jsonb;not null;default:'{}'" json:"section_scores"` // "vocab":"7/10"
	Status         string            `gorm:"size:20;not null;default:'in_progress'" json:"status"`
}

func (ExamSession) TableName() string { return "mock_exam_sessions" }

// WrongAnswer is one incorrectly-answered question — the 错题本 entry.
type WrongAnswer struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	UserID       int64     `gorm:"not null" json:"user_id"`
	SessionID    int64     `gorm:"not null" json:"session_id"`
	QuestionID   string    `gorm:"size:100;not null" json:"question_id"`
	QuestionType string    `gorm:"size:20;not null" json:"question_type"`
	SourceID     *string   `gorm:"size:100" json:"source_id"`
	CorrectAnswer string   `gorm:"not null" json:"correct_answer"`
	UserAnswer   string    `gorm:"not null" json:"user_answer"`
	CreatedAt    time.Time `gorm:"not null;default:now" json:"created_at"`
}

func (WrongAnswer) TableName() string { return "mock_exam_wrong_answers" }
