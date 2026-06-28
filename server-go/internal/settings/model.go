package settings

import "time"

type UserLLMSettings struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"uniqueIndex;not null" json:"user_id"`
	APIKey    string    `gorm:"type:text;default:''" json:"api_key"`
	BaseURL   string    `gorm:"type:text;default:''" json:"base_url"`
	Model     string    `gorm:"size:100;default:''" json:"model"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UserLLMSettings) TableName() string {
	return "user_llm_settings"
}
