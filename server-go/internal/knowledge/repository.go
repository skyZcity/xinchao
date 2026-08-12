package knowledge

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateSource(source *KnowledgeSource) error {
	return r.db.Create(source).Error
}

func (r *Repository) GetSourceByID(id int64) (*KnowledgeSource, error) {
	var source KnowledgeSource
	if err := r.db.First(&source, id).Error; err != nil {
		return nil, fmt.Errorf("get source: %w", err)
	}
	return &source, nil
}

func (r *Repository) GetSourceByIDAndUser(id, userID int64) (*KnowledgeSource, error) {
	var source KnowledgeSource
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&source).Error; err != nil {
		return nil, fmt.Errorf("get source: %w", err)
	}
	return &source, nil
}

func (r *Repository) ListSourcesByUser(userID int64) ([]KnowledgeSource, error) {
	var sources []KnowledgeSource
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&sources).Error; err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	return sources, nil
}

func (r *Repository) DeleteSource(id, userID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("source_id = ?", id).Delete(&KnowledgeChunk{}).Error; err != nil {
			return fmt.Errorf("delete chunks: %w", err)
		}
		if err := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&KnowledgeSource{}).Error; err != nil {
			return fmt.Errorf("delete source: %w", err)
		}
		return nil
	})
}

func (r *Repository) CreateChunks(chunks []KnowledgeChunk) error {
	return r.db.CreateInBatches(chunks, 100).Error
}

func (r *Repository) UpdateSourceChunkCount(sourceID int64, count int) error {
	return r.db.Model(&KnowledgeSource{}).Where("id = ?", sourceID).Update("chunk_count", count).Error
}

func (r *Repository) SearchSimilarChunks(embedding []float32, limit int) ([]KnowledgeChunk, error) {
	var chunks []KnowledgeChunk
	err := r.db.Raw(`
		SELECT id, source_id, content, metadata, created_at
		FROM knowledge_chunks
		WHERE embedding IS NOT NULL
		ORDER BY embedding <=> ?
		LIMIT ?
	`, fmt.Sprintf("[%v]", float32SliceToString(embedding)), limit).Scan(&chunks).Error
	if err != nil {
		return nil, fmt.Errorf("search similar: %w", err)
	}
	return chunks, nil
}

func (r *Repository) SearchSimilarChunksByUser(userID int64, embedding []float32, limit int) ([]KnowledgeChunk, error) {
	var chunks []KnowledgeChunk
	err := r.db.Raw(`
		SELECT kc.id, kc.source_id, kc.content, kc.metadata, kc.created_at
		FROM knowledge_chunks kc
		JOIN knowledge_sources ks ON kc.source_id = ks.id
		WHERE ks.user_id = ? AND kc.embedding IS NOT NULL
		ORDER BY kc.embedding <=> ?
		LIMIT ?
	`, userID, fmt.Sprintf("[%v]", float32SliceToString(embedding)), limit).Scan(&chunks).Error
	if err != nil {
		return nil, fmt.Errorf("search similar by user: %w", err)
	}
	return chunks, nil
}

func float32SliceToString(f []float32) string {
	// Use a strings.Builder instead of repeated += concatenation. The latter is
	// O(n^2) in the slice length because each += may copy the entire
	// accumulated string. Embeddings are typically 1536 dimensions, so this
	// matters on the hot RAG-search path (every chat message).
	var b strings.Builder
	b.Grow(len(f) * 12) // heuristic: ~10 chars per float plus commas
	for i, v := range f {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%f", v)
	}
	return b.String()
}
