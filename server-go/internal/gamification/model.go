package gamification

import "time"

type DailyTask struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;index" json:"user_id"`
	TaskDate  time.Time `gorm:"type:date;not null;default:CURRENT_DATE" json:"task_date"`
	TaskType  string    `gorm:"size:50;not null" json:"task_type"`
	Target    int       `gorm:"default:1" json:"target"`
	Progress  int       `gorm:"default:0" json:"progress"`
	Completed bool      `gorm:"default:false" json:"completed"`
	Reward    int       `gorm:"default:0" json:"reward"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (DailyTask) TableName() string {
	return "daily_tasks"
}

type Achievement struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"not null;index" json:"user_id"`
	BadgeType   string    `gorm:"size:50;not null;uniqueIndex:idx_user_badge" json:"badge_type"`
	BadgeName   string    `gorm:"size:100;not null" json:"badge_name"`
	Description string    `gorm:"type:text;default:''" json:"description"`
	EarnedAt    time.Time `gorm:"autoCreateTime" json:"earned_at"`
}

func (Achievement) TableName() string {
	return "achievements"
}

type UserPoints struct {
	UserID      int64     `gorm:"primaryKey" json:"user_id"`
	TotalPoints int       `gorm:"default:0" json:"total_points"`
	Level       int       `gorm:"default:1" json:"level"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserPoints) TableName() string {
	return "user_points"
}

var TaskTemplates = []struct {
	Type     string
	Target   int
	Reward   int
}{
	{"send_messages", 5, 10},
	{"learn_vocabulary", 3, 10},
	{"start_conversation", 1, 5},
	{"play_audio", 3, 5},
}

var BadgeDefinitions = []struct {
	Type        string
	Name        string
	Description string
}{
	{"first_conversation", "初次对话", "完成第一次 AI 对话"},
	{"vocabulary_collector", "词汇收集者", "收藏 10 个生词"},
	{"streak_3", "三天打鱼", "连续学习 3 天"},
	{"streak_7", "一周坚持", "连续学习 7 天"},
	{"streak_30", "月度达人", "连续学习 30 天"},
	{"message_100", "百句突破", "累计发送 100 条消息"},
	{"message_500", "五百句", "累计发送 500 条消息"},
	{"level_5", "进阶学习者", "达到 5 级"},
	{"level_10", "高级学习者", "达到 10 级"},
}
