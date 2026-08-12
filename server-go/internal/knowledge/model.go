package knowledge

import (
	"time"
)

type KnowledgeSource struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"not null;index" json:"user_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text;default:''" json:"description"`
	SourceType  string    `gorm:"size:50;default:text" json:"source_type"`
	Language    string    `gorm:"size:20;default:vi" json:"language"`
	ChunkCount  int       `gorm:"default:0" json:"chunk_count"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (KnowledgeSource) TableName() string {
	return "knowledge_sources"
}

type KnowledgeChunk struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	SourceID  int64     `gorm:"not null;index" json:"source_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Embedding string    `gorm:"type:vector(1536)" json:"-"` // pgvector stores the serialized embedding
	Metadata  string    `gorm:"type:jsonb;default:'{}'" json:"-"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (KnowledgeChunk) TableName() string {
	return "knowledge_chunks"
}
