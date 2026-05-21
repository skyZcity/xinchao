package memory

import "time"

type LearningProfile struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"not null;uniqueIndex" json:"user_id"`
	Summary    string    `gorm:"default:''" json:"summary"`
	Strengths  string    `gorm:"default:''" json:"strengths"`
	Weaknesses string    `gorm:"default:''" json:"weaknesses"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (LearningProfile) TableName() string {
	return "learning_profiles"
}
