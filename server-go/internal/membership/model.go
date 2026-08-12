package membership

import "time"

type Subscription struct {
	ID                int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID            int64      `gorm:"not null;index" json:"user_id"`
	Plan              string     `gorm:"not null;default:'free'" json:"plan"`
	MessagesToday     int        `gorm:"default:0" json:"messages_today"`
	LastMessageDate   *time.Time `json:"last_message_date"`
	ExpiredAt         *time.Time `json:"expired_at"`
	TotalMessagesAll  int64      `gorm:"default:0;column:total_messages_all" json:"total_messages_all"`
	TotalConvsAll     int64      `gorm:"default:0;column:total_convs_all" json:"total_convs_all"`
	TotalVocabAll     int64      `gorm:"default:0;column:total_vocab_all" json:"total_vocab_all"`
	CreatedAt         time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}

type MembershipStatus struct {
	Plan           string  `json:"plan"`
	MessagesToday  int     `json:"messages_today"`
	MessagesLimit  int     `json:"messages_limit"`
	CanSendMessage bool    `json:"can_send_message"`
	ExpiredAt      *string `json:"expired_at"`
}

const (
	PlanFree = "free"
	PlanPro  = "pro"
	FreeMessagesLimit = 20
)