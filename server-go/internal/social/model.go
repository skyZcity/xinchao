package social

import "time"

// UserLite is a minimal user projection used in social lookups.
type UserLite struct {
	ID       int64  `gorm:"primaryKey" json:"id"`
	Username string `gorm:"size:100" json:"username"`
	Nickname string `gorm:"size:100" json:"nickname"`
}

func (UserLite) TableName() string { return "users" }

// StreakFreeze represents one purchased streak-freeze card. When a user would
// otherwise lose their consecutive-day streak for a missed date, an unused
// freeze covering that date is consumed to preserve it.
type StreakFreeze struct {
	ID         int64     `gorm:"primaryKey" json:"id"`
	UserID     int64     `gorm:"not null;index" json:"user_id"`
	FreezeDate time.Time `gorm:"type:date;not null" json:"freeze_date"`
	Used       bool      `gorm:"not null;default:false" json:"used"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (StreakFreeze) TableName() string { return "user_streak_freezes" }

// WeeklyChallenge is a user-defined weekly goal (e.g. "review 50 cards this
// week"). One active challenge per (user_id, week_start, challenge_type).
type WeeklyChallenge struct {
	ID            int64     `gorm:"primaryKey" json:"id"`
	UserID        int64     `gorm:"not null;index" json:"user_id"`
	ChallengeType string    `gorm:"size:50;not null" json:"challenge_type"`
	Target        int       `gorm:"not null" json:"target"`
	Reward        int       `gorm:"not null;default:0" json:"reward"`
	WeekStart     time.Time `gorm:"type:date;not null" json:"week_start"`
	WeekEnd       time.Time `gorm:"type:date;not null" json:"week_end"`
	Progress      int       `gorm:"not null;default:0" json:"progress"`
	Completed     bool      `gorm:"not null;default:false" json:"completed"`
	Claimed       bool      `gorm:"not null;default:false" json:"claimed"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (WeeklyChallenge) TableName() string { return "weekly_challenges" }

// FriendshipStatus values.
const (
	FriendshipPending  = "pending"
	FriendshipAccepted = "accepted"
)

// Friendship is a directed friend request. A mutual friendship is represented
// as two accepted rows (A→B and B→A).
type Friendship struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	RequesterID int64     `gorm:"not null;index" json:"requester_id"`
	AddresseeID int64     `gorm:"not null;index" json:"addressee_id"`
	Status      string    `gorm:"size:20;not null;default:'pending'" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Friendship) TableName() string { return "friendships" }

// LeaderboardEntry is a friend (or nearby user) ranked by points.
type LeaderboardEntry struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	Points      int    `json:"points"`
	Level       int    `json:"level"`
	Streak      int    `json:"streak"`
	IsMe        bool   `json:"is_me"`
	Rank        int    `json:"rank"`
}
