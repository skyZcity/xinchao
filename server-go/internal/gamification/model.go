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
	{"review_cards", 5, 10},
	{"learn_grammar", 1, 10},
	{"review_grammar", 5, 10},
	{"learn_alphabet", 1, 15},
}

var BadgeDefinitions = []struct {
	Type        string
	Name        string
	Description string
}{
	// Existing
	{"first_conversation", "初次对话", "完成第一次 AI 对话"},
	{"vocabulary_collector", "词汇收集者", "收藏 10 个生词"},
	{"streak_3", "三天打鱼", "连续学习 3 天"},
	{"streak_7", "一周坚持", "连续学习 7 天"},
	{"streak_30", "月度达人", "连续学习 30 天"},
	{"message_100", "百句突破", "累计发送 100 条消息"},
	{"message_500", "五百句", "累计发送 500 条消息"},
	{"level_5", "进阶学习者", "达到 5 级"},
	{"level_10", "高级学习者", "达到 10 级"},
	// Beginner learning
	{"alphabet_master_vi", "越南语字母大师", "完成越南语全部字母学习"},
	{"alphabet_master_ja", "五十音达人", "完成平假名和片假名学习"},
	{"grammar_10", "语法入门", "学习 10 个语法点"},
	{"grammar_30", "语法进阶", "学习 30 个语法点"},
	{"card_100", "百词斩", "累计复习 100 张单词卡"},
	{"card_500", "五百词", "累计复习 500 张单词卡"},
	{"deck_complete_3", "三套卡组", "完成 3 套单词卡学习"},
	{"srs_streak_7", "记忆达人", "连续 7 天使用单词卡复习"},
}
