package gamification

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

func (r *Repository) GetOrCreateDailyTasks(userID int64, date time.Time) ([]DailyTask, error) {
	var tasks []DailyTask
	dateStr := date.Format("2006-01-02")

	if err := r.db.Where("user_id = ? AND task_date = ?", userID, dateStr).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}

	if len(tasks) == 0 {
		for _, tmpl := range TaskTemplates {
			task := DailyTask{
				UserID:   userID,
				TaskDate: date,
				TaskType: tmpl.Type,
				Target:   tmpl.Target,
				Reward:   tmpl.Reward,
			}
			if err := r.db.Create(&task).Error; err != nil {
				return nil, fmt.Errorf("create task: %w", err)
			}
			tasks = append(tasks, task)
		}
	}

	return tasks, nil
}

func (r *Repository) UpdateTaskProgress(userID int64, taskType string, increment int) error {
	today := time.Now().Format("2006-01-02")
	return r.db.Model(&DailyTask{}).
		Where("user_id = ? AND task_date = ? AND task_type = ? AND completed = FALSE", userID, today, taskType).
		Update("progress", gorm.Expr("progress + ?", increment)).Error
}

func (r *Repository) CheckAndCompleteTasks(userID int64) ([]DailyTask, error) {
	today := time.Now().Format("2006-01-02")
	var tasks []DailyTask

	if err := r.db.Where("user_id = ? AND task_date = ? AND completed = FALSE AND progress >= target", userID, today).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("find completable: %w", err)
	}

	var completed []DailyTask
	for _, task := range tasks {
		if err := r.db.Model(&task).Update("completed", true).Error; err != nil {
			continue
		}
		completed = append(completed, task)
	}

	return completed, nil
}

func (r *Repository) GetAchievements(userID int64) ([]Achievement, error) {
	var achievements []Achievement
	if err := r.db.Where("user_id = ?", userID).Order("earned_at DESC").Find(&achievements).Error; err != nil {
		return nil, fmt.Errorf("get achievements: %w", err)
	}
	return achievements, nil
}

func (r *Repository) HasAchievement(userID int64, badgeType string) (bool, error) {
	var count int64
	if err := r.db.Model(&Achievement{}).Where("user_id = ? AND badge_type = ?", userID, badgeType).Count(&count).Error; err != nil {
		return false, fmt.Errorf("check achievement: %w", err)
	}
	return count > 0, nil
}

// ListBadgeTypes returns the set of badge_type strings the user has already
// earned, in a single query. Use this instead of N x HasAchievement calls
// when checking many candidate badges (e.g. CheckAchievements).
func (r *Repository) ListBadgeTypes(userID int64) (map[string]struct{}, error) {
	var rows []string
	if err := r.db.Model(&Achievement{}).
		Where("user_id = ?", userID).
		Pluck("badge_type", &rows).Error; err != nil {
		return nil, fmt.Errorf("list badge types: %w", err)
	}
	have := make(map[string]struct{}, len(rows))
	for _, t := range rows {
		have[t] = struct{}{}
	}
	return have, nil
}

func (r *Repository) AwardAchievement(userID int64, badgeType, badgeName, description string) error {
	achievement := Achievement{
		UserID:      userID,
		BadgeType:   badgeType,
		BadgeName:   badgeName,
		Description: description,
	}
	return r.db.Create(&achievement).Error
}

func (r *Repository) AddPoints(userID int64, points int) (int, int, error) {
	var up UserPoints
	err := r.db.Where("user_id = ?", userID).First(&up).Error
	if err == gorm.ErrRecordNotFound {
		up = UserPoints{UserID: userID, TotalPoints: points, Level: 1}
		if err := r.db.Create(&up).Error; err != nil {
			return 0, 0, fmt.Errorf("create points: %w", err)
		}
		return up.TotalPoints, up.Level, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("get points: %w", err)
	}

	up.TotalPoints += points
	newLevel := calculateLevel(up.TotalPoints)
	if newLevel > up.Level {
		up.Level = newLevel
	}

	if err := r.db.Save(&up).Error; err != nil {
		return 0, 0, fmt.Errorf("update points: %w", err)
	}

	return up.TotalPoints, up.Level, nil
}

func (r *Repository) GetUserPoints(userID int64) (*UserPoints, error) {
	var up UserPoints
	if err := r.db.Where("user_id = ?", userID).First(&up).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return &UserPoints{UserID: userID}, nil
		}
		return nil, fmt.Errorf("get points: %w", err)
	}
	return &up, nil
}

func calculateLevel(totalPoints int) int {
	level := 1
	threshold := 100
	for totalPoints >= threshold {
		level++
		threshold += level * 50
	}
	return level
}
