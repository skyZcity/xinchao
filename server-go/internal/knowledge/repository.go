package knowledge

import (
	"fmt"
	"strconv"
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

func (r *Repository) ListSourcesByUser(userID int64, limit, offset int) ([]KnowledgeSource, error) {
	var sources []KnowledgeSource
	q := r.db.Where("user_id = ?", userID)
	if limit > 0 {
		q = q.Limit(limit)
	}
	if offset > 0 {
		q = q.Offset(offset)
	}
	if err := q.Order("created_at DESC").Find(&sources).Error; err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	return sources, nil
}

// CountChunksByUser returns the total number of embedded chunks across all of a
// user's knowledge sources. Used by GetStats so we don't have to load every
// source row just to sum a single column.
func (r *Repository) CountChunksByUser(userID int64) (int, error) {
	var total int64
	if err := r.db.Model(&KnowledgeSource{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(chunk_count), 0)").
		Scan(&total).Error; err != nil {
		return 0, fmt.Errorf("count chunks: %w", err)
	}
	// Scan into int64 then cap to int to avoid overflow on 32-bit platforms.
	if total > int64(^uint(0)>>1) {
		total = int64(^uint(0) >> 1)
	}
	return int(total), nil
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

func (r *Repository) SearchSimilarChunksByUser(userID int64, embedding []float32, limit int) ([]KnowledgeChunk, []float64, error) {
	type row struct {
		KnowledgeChunk
		Score float64 `gorm:"column:score"`
	}
	var rows []row
	err := r.db.Raw(`
		SELECT kc.id, kc.source_id, kc.content, kc.metadata, kc.created_at,
		       kc.embedding <=> ? AS score
		FROM knowledge_chunks kc
		JOIN knowledge_sources ks ON kc.source_id = ks.id
		WHERE ks.user_id = ? AND kc.embedding IS NOT NULL
		ORDER BY score
		LIMIT ?
	`, userID, fmt.Sprintf("[%v]", float32SliceToString(embedding)), limit).Scan(&rows).Error
	if err != nil {
		return nil, nil, fmt.Errorf("search similar by user: %w", err)
	}
	chunks := make([]KnowledgeChunk, len(rows))
	scores := make([]float64, len(rows))
	for i, r := range rows {
		chunks[i] = r.KnowledgeChunk
		scores[i] = r.Score
	}
	return chunks, scores, nil
}

func float32SliceToString(f []float32) string {
	// Use a strings.Builder instead of repeated += concatenation. The latter is
	// O(n^2) in the slice length because each += may copy the entire
	// accumulated string. Embeddings are typically 1536 dimensions, so this
	// matters on the hot RAG-search path (every chat message).
	//
	// strconv.FormatFloat with 'f' format emits fixed-point decimal (no
	// scientific notation, which pgvector's element parser may not accept for
	// all builds). We then strip trailing zeros — "0.500000" → "0.5",
	// "0.000000" → "0" — shrinking the serialized vector ~30% with zero
	// precision loss, since the trailing zeros are artifacts of fixed-precision
	// formatting, not meaningful embedding data.
	var b strings.Builder
	b.Grow(len(f) * 10)
	for i, v := range f {
		if i > 0 {
			b.WriteByte(',')
		}
		s := strconv.FormatFloat(float64(v), 'f', 6, 32)
		if dot := strings.IndexByte(s, '.'); dot >= 0 {
			s = strings.TrimRight(s, "0")
			s = strings.TrimSuffix(s, ".")
		}
		b.WriteString(s)
	}
	return b.String()
}
