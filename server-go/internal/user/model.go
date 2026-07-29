package user

import "time"

type User struct {
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Email             *string   `gorm:"uniqueIndex" json:"email"`
	Username          *string   `gorm:"column:username;uniqueIndex" json:"username"`
	PasswordHash      string    `gorm:"column:password_hash;default:''" json:"-"`
	Nickname          string    `gorm:"default:''" json:"nickname"`
	Avatar            string    `gorm:"default:''" json:"avatar"`
	GoogleID          string    `gorm:"default:''" json:"google_id"`
	WechatID          *string   `gorm:"column:wechat_id;uniqueIndex" json:"-"`
	PreferredLanguage string    `gorm:"column:preferred_language;default:'vi'" json:"preferred_language"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

func StringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
