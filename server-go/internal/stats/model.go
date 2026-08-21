package stats

import "time"

type LearningStats struct {
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID            int64     `gorm:"not null;index" json:"user_id"`
	StatDate          time.Time `gorm:"type:date;not null" json:"stat_date"`
	ConversationCount int       `gorm:"default:0" json:"conversation_count"`
	MessageCount      int       `gorm:"default:0" json:"message_count"`
	VocabularyCount   int       `gorm:"default:0" json:"vocabulary_count"`
	StreakDays        int       `gorm:"default:0" json:"streak_days"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (LearningStats) TableName() string {
	return "learning_stats"
}

// HasActivity reports whether the row records any learning activity — used by
// the streak-freeze logic to decide whether a freeze should be consumed.
func (s LearningStats) HasActivity() bool {
	return s.ConversationCount > 0 || s.MessageCount > 0 || s.VocabularyCount > 0
}

type StatsSummary struct {
	Today StatsDetail `json:"today"`
	Total StatsDetail `json:"total"`
}

type StatsDetail struct {
	Conversations int `json:"conversations"`
	Messages      int `json:"messages"`
	Vocabulary    int `json:"vocabulary"`
	Streak        int `json:"streak"`
}