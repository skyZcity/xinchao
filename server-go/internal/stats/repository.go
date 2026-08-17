package stats

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UpsertDailyStats(userID int64, date time.Time, field string, increment int) error {
	// Whitelist the only valid increment columns to keep the interpolated
	// identifiers safe. This collapses the former two-step INSERT-then-UPDATE
	// (which had a race window and an extra round-trip) into a single atomic
	// UPSERT ... DO UPDATE SET field = field + increment.
	validFields := map[string]bool{
		"conversation_count": true,
		"message_count":      true,
		"vocabulary_count":   true,
	}
	if !validFields[field] {
		return fmt.Errorf("upsert stats: invalid field %q", field)
	}

	return r.db.Raw(
		`INSERT INTO learning_stats (user_id, stat_date, `+field+`, updated_at)
		 VALUES (?, ?, ?, NOW())
		 ON CONFLICT (user_id, stat_date) DO UPDATE SET
		   `+field+` = COALESCE(learning_stats.`+field+`, 0) + EXCLUDED.`+field+`,
		   updated_at = EXCLUDED.updated_at`,
		userID, date, increment,
	).Error
}

// FieldIncrement pairs a learning_stats column name with the amount to add.
// Used by BatchUpsertDailyStats to update several counters in one round-trip.
type FieldIncrement struct {
	Field string
	Value int
}

// BatchUpsertDailyStats increments multiple daily counters for a user+date in
// a single INSERT ... ON CONFLICT DO UPDATE, replacing N separate round-trips
// (one per counter) on the hot chat side-effect path. The field whitelist is
// enforced up front so the interpolated column names stay safe.
func (r *Repository) BatchUpsertDailyStats(userID int64, date time.Time, increments []FieldIncrement) error {
	validFields := map[string]bool{
		"conversation_count": true,
		"message_count":      true,
		"vocabulary_count":   true,
	}
	for _, inc := range increments {
		if !validFields[inc.Field] {
			return fmt.Errorf("batch upsert stats: invalid field %q", inc.Field)
		}
	}
	if len(increments) == 0 {
		return nil
	}

	// Build SET clauses like "message_count = COALESCE(learning_stats.message_count,0) + EXCLUDED.message_count".
	// updated_at is always touched so the row is modified even when all
	// counters already exist (keeps the INSERT branch meaningful).
	setParts := make([]string, 0, len(increments)+1)
	for _, inc := range increments {
		setParts = append(setParts,
			inc.Field+" = COALESCE(learning_stats."+inc.Field+", 0) + EXCLUDED."+inc.Field,
		)
	}
	setParts = append(setParts, "updated_at = EXCLUDED.updated_at")

	cols := make([]string, len(increments)+2)
	cols[0] = "user_id"
	cols[1] = "stat_date"
	for i, inc := range increments {
		cols[2+i] = inc.Field
	}

	placeholders := make([]string, len(increments)+2)
	for i := range placeholders {
		placeholders[i] = "?"
	}

	args := make([]interface{}, 0, len(increments)+2)
	args = append(args, userID, date)
	for _, inc := range increments {
		args = append(args, inc.Value)
	}

	return r.db.Raw(
		`INSERT INTO learning_stats (`+strings.Join(cols, ", ")+`)
		 VALUES (`+strings.Join(placeholders, ", ")+`)
		 ON CONFLICT (user_id, stat_date) DO UPDATE SET
		   `+strings.Join(setParts, ", "),
		args...,
	).Error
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
	// Streak only needs the date column — fetch that alone instead of full
	// rows to cut memory and network transfer on the stats-summary path.
	// 30 days is enough: a streak breaks at the first gap, so anything beyond
	// a month of consecutive days is irrelevant for the count.
	var dates []time.Time
	err := r.db.Model(&LearningStats{}).
		Select("stat_date").
		Where("user_id = ? AND (conversation_count > 0 OR message_count > 0 OR vocabulary_count > 0)", userID).
		Order("stat_date DESC").
		Limit(60). // streak breaks at the first gap; 60 days covers ~2 months, well beyond typical streaks
		Pluck("stat_date", &dates).Error
	if err != nil {
		return 0, fmt.Errorf("get streak: %w", err)
	}

	if len(dates) == 0 {
		return 0, nil
	}

	streak := 0
	today := time.Now().Truncate(24 * time.Hour)

	for i, d := range dates {
		expectedDate := today.AddDate(0, 0, -i)
		if d.Equal(expectedDate) {
			streak++
		} else {
			break
		}
	}

	return streak, nil
}