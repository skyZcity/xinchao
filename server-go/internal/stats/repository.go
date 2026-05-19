package stats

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

func (r *Repository) UpsertDailyStats(userID int64, date time.Time, field string, increment int) error {
	stats := &LearningStats{
		UserID:   userID,
		StatDate: date,
	}

	result := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "stat_date"}},
		DoUpdates: clause.AssignmentColumns([]string{field, "updated_at"}),
	}).Create(stats)

	if result.Error != nil {
		return fmt.Errorf("upsert stats: %w", result.Error)
	}

	// Increment the field
	return r.db.Model(&LearningStats{}).
		Where("user_id = ? AND stat_date = ?", userID, date).
		Update(field, gorm.Expr(field+" + ?", increment)).Error
}

func (r *Repository) GetStatsByUser(userID int64, startDate, endDate time.Time) ([]LearningStats, error) {
	var stats []LearningStats
	if err := r.db.Where("user_id = ? AND stat_date >= ? AND stat_date <= ?", userID, startDate, endDate).
		Order("stat_date DESC").
		Find(&stats).Error; err != nil {
		return nil, fmt.Errorf("get stats: %w", err)
	}
	return stats, nil
}

func (r *Repository) GetTodayStats(userID int64) (*LearningStats, error) {
	today := time.Now().Truncate(24 * time.Hour)
	var stats LearningStats
	err := r.db.Where("user_id = ? AND stat_date = ?", userID, today).First(&stats).Error
	if err == gorm.ErrRecordNotFound {
		return &LearningStats{
			UserID:            userID,
			StatDate:          today,
			ConversationCount: 0,
			MessageCount:      0,
			VocabularyCount:   0,
			StreakDays:        0,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get today stats: %w", err)
	}
	return &stats, nil
}

func (r *Repository) GetTotalStats(userID int64) (int64, int64, int64, error) {
	var result struct {
		TotalConversations int64
		TotalMessages      int64
		TotalVocabulary    int64
	}

	err := r.db.Model(&LearningStats{}).
		Select("SUM(conversation_count) as total_conversations, SUM(message_count) as total_messages, SUM(vocabulary_count) as total_vocabulary").
		Where("user_id = ?", userID).
		Scan(&result).Error

	if err != nil {
		return 0, 0, 0, fmt.Errorf("get total stats: %w", err)
	}

	return result.TotalConversations, result.TotalMessages, result.TotalVocabulary, nil
}

func (r *Repository) GetStreak(userID int64) (int, error) {
	var stats []LearningStats
	err := r.db.Where("user_id = ? AND (conversation_count > 0 OR message_count > 0 OR vocabulary_count > 0)", userID).
		Order("stat_date DESC").
		Limit(365).
		Find(&stats).Error
	if err != nil {
		return 0, fmt.Errorf("get streak: %w", err)
	}

	if len(stats) == 0 {
		return 0, nil
	}

	streak := 0
	today := time.Now().Truncate(24 * time.Hour)

	for i, s := range stats {
		expectedDate := today.AddDate(0, 0, -i)
		if s.StatDate.Equal(expectedDate) {
			streak++
		} else {
			break
		}
	}

	return streak, nil
}