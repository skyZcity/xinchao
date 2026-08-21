package gamification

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

func (r *Repository) GetOrCreateDailyTasks(userID int64, date time.Time) ([]DailyTask, error) {
	// Single round-trip: INSERT all 7 task templates with ON CONFLICT
	// DO UPDATE SET <no-op> RETURNING *. The no-op update (task_date = task_date)
	// is required for Postgres to return the existing row on conflict — plain
	// DO NOTHING returns nothing for conflicting rows, forcing a follow-up
	// SELECT. This collapses the previous find (1 RT) + insert-missing (1 RT)
	// + re-read (1 RT) = 2-3 round-trips into one, and the bulk insert replaces
	// the old per-template loop (7 INSERTs). The UNIQUE(user_id, task_date,
	// task_type) constraint makes concurrent duplicates safe.
	tasksToInsert := make([]DailyTask, 0, len(TaskTemplates))
	for _, tmpl := range TaskTemplates {
		tasksToInsert = append(tasksToInsert, DailyTask{
			UserID:   userID,
			TaskDate: date,
			TaskType: tmpl.Type,
			Target:   tmpl.Target,
			Reward:   tmpl.Reward,
		})
	}
	var tasks []DailyTask
	err := r.db.Model(&DailyTask{}).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "task_date"}, {Name: "task_type"}},
			DoUpdates: clause.AssignmentColumns([]string{"task_date"}),
		}).
		Clauses(clause.Returning{}).
		Create(&tasksToInsert).
		Scan(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("upsert daily tasks: %w", err)
	}
	return tasks, nil
}

// IncrementAndCheckTask atomically increments a task's progress counter and,
// if the new progress meets or exceeds the target, marks it completed and
// returns the updated row. This collapses the former UpdateTaskProgress
// (UPDATE, 1 RT) + CheckAndCompleteTasks (UPDATE ... RETURNING, 1 RT) pair
// into a single round-trip on the hot path after every user action.
// Returns nil, nil when the task is not yet complete.
func (r *Repository) IncrementAndCheckTask(userID int64, taskType string, increment int) (*DailyTask, error) {
	today := time.Now().Format("2006-01-02")
	var completed DailyTask
	err := r.db.Raw(`
		WITH updated AS (
			UPDATE daily_tasks
			SET progress = progress + ?
			WHERE user_id = ? AND task_date = ? AND task_type = ? AND completed = FALSE
			RETURNING *
		)
		SELECT * FROM updated WHERE progress >= target
	`, increment, userID, today, taskType).Scan(&completed).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("increment and check task: %w", err)
	}
	return &completed, nil
}

func (r *Repository) UpdateTaskProgress(userID int64, taskType string, increment int) error {
	today := time.Now().Format("2006-01-02")
	return r.db.Model(&DailyTask{}).
		Where("user_id = ? AND task_date = ? AND task_type = ? AND completed = FALSE", userID, today, taskType).
		Update("progress", gorm.Expr("progress + ?", increment)).Error
}

func (r *Repository) CheckAndCompleteTasks(userID int64) ([]DailyTask, error) {
	today := time.Now().Format("2006-01-02")
	var completed []DailyTask
	// Single round-trip: UPDATE ... RETURNING * marks completable tasks done
	// and returns the updated rows, collapsing the previous find + update +
	// re-read sequence (3 queries) into one.
	err := r.db.Raw(`
		UPDATE daily_tasks SET completed = TRUE
		WHERE user_id = ? AND task_date = ? AND completed = FALSE AND progress >= target
		RETURNING *
	`, userID, today).Scan(&completed).Error
	if err != nil {
		return nil, fmt.Errorf("complete tasks: %w", err)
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

// BatchAwardAchievements inserts multiple achievements in a single round-trip.
// ON CONFLICT DO NOTHING tolerates the race where two concurrent requests both
// pass the ListBadgeTypes pre-check for the same badge — the loser is silently
// skipped instead of failing the whole batch.
func (r *Repository) BatchAwardAchievements(achievements []Achievement) error {
	if len(achievements) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&achievements).Error
}

func (r *Repository) AddPoints(userID int64, points int) (int, int, error) {
	// Wrap the read-modify-write in a transaction with a row-level lock so
	// concurrent task completions (e.g. finishing multiple daily tasks at once)
	// can't both read the same total_points and overwrite each other's update.
	tx := r.db.Begin()

	var up UserPoints
	err := tx.Where("user_id = ?", userID).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&up).Error

	if err == gorm.ErrRecordNotFound {
		// No row yet — insert a placeholder. Use ON CONFLICT DO NOTHING so a
		// concurrent transaction that wins the race to insert doesn't fail us;
		// we just re-read under the lock below.
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&UserPoints{UserID: userID, TotalPoints: 0, Level: 1}).Error; err != nil {
			tx.Rollback()
			return 0, 0, fmt.Errorf("init points row: %w", err)
		}
		if err := tx.Where("user_id = ?", userID).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&up).Error; err != nil {
			tx.Rollback()
			return 0, 0, fmt.Errorf("read points: %w", err)
		}
	} else if err != nil {
		tx.Rollback()
		return 0, 0, fmt.Errorf("get points: %w", err)
	}

	// Increment under the row lock so no concurrent AddPoints can read a
	// stale total_points and lose this update.
	newTotal := up.TotalPoints + points
	if err := tx.Model(&up).Update("total_points", newTotal).Error; err != nil {
		tx.Rollback()
		return 0, 0, fmt.Errorf("update points: %w", err)
	}
	up.TotalPoints = newTotal

	newLevel := calculateLevel(up.TotalPoints)
	if newLevel > up.Level {
		if err := tx.Model(&up).Update("level", newLevel).Error; err != nil {
			tx.Rollback()
			return 0, 0, fmt.Errorf("update level: %w", err)
		}
		up.Level = newLevel
	}

	tx.Commit()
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

// GetUsersPoints returns points+level for a batch of user IDs. Users without a
// row get a zero-value entry so the caller can render them with 0 points.
func (r *Repository) GetUsersPoints(userIDs []int64) ([]UserPoints, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var ups []UserPoints
	if err := r.db.Where("user_id IN ?", userIDs).Find(&ups).Error; err != nil {
		return nil, fmt.Errorf("get users points: %w", err)
	}
	byID := map[int64]UserPoints{}
	for _, u := range ups {
		byID[u.UserID] = u
	}
	result := make([]UserPoints, 0, len(userIDs))
	for _, id := range userIDs {
		if u, ok := byID[id]; ok {
			result = append(result, u)
		} else {
			result = append(result, UserPoints{UserID: id})
		}
	}
	return result, nil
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
