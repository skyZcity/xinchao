package chat

import "time"

type Conversation struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         int64     `gorm:"not null;index" json:"user_id"`
	Title          string    `gorm:"default:''" json:"title"`
	Scene          string    `gorm:"not null;default:'daily'" json:"scene"`
	TargetLanguage string    `gorm:"column:target_language;default:'vi'" json:"target_language"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Conversation) TableName() string {
	return "conversations"
}

type Message struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ConversationID int64     `gorm:"not null;index" json:"conversation_id"`
	Role           string    `gorm:"not null" json:"role"`
	Content        string    `gorm:"type:text;not null" json:"content"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Message) TableName() string {
	return "messages"
}

type Correction struct {
	Original    string `json:"original"`
	Corrected   string `json:"corrected"`
	Explanation string `json:"explanation"`
}

type AIMessageOutput struct {
	Vietnamese     string      `json:"vietnamese"`
	Japanese       string      `json:"japanese"`
	English        string      `json:"english"`
	Chinese        string      `json:"chinese"`
	Pronunciation  string      `json:"pronunciation"`
	PronunciationVi string     `json:"pronunciation_vi"`
	PronunciationJa string     `json:"pronunciation_ja"`
	PronunciationEn string     `json:"pronunciation_en"`
	Explanation    string      `json:"explanation"`
	Grammar        string      `json:"grammar"`
	NextQuestion   string      `json:"next_question"`
	Correction     *Correction `json:"correction,omitempty"`
}

type Vocabulary struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID          int64     `gorm:"not null;index" json:"user_id"`
	Vietnamese      string    `gorm:"not null" json:"vietnamese"`
	Japanese        string    `gorm:"default:''" json:"japanese"`
	English         string    `gorm:"default:''" json:"english"`
	ChineseText     string    `gorm:"not null" json:"chinese_text"`
	Pronunciation   string    `gorm:"default:''" json:"pronunciation"`
	PronunciationJA string    `gorm:"column:pronunciation_ja;default:''" json:"pronunciation_ja"`
	PronunciationEN string    `gorm:"column:pronunciation_en;default:''" json:"pronunciation_en"`
	Furigana        string    `gorm:"default:''" json:"furigana"`
	Pinyin          string    `gorm:"default:''" json:"pinyin"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Vocabulary) TableName() string {
	return "vocabulary"
}