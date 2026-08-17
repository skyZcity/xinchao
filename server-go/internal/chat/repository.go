package chat

import (
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateConversation(userID int64, scene, targetLanguage string) (*Conversation, error) {
	conv := &Conversation{UserID: userID, Scene: scene, TargetLanguage: targetLanguage}
	if err := r.db.Create(conv).Error; err != nil {
		return nil, fmt.Errorf("create conversation: %w", err)
	}
	return conv, nil
}

func (r *Repository) GetConversationByID(id int64) (*Conversation, error) {
	var conv Conversation
	if err := r.db.First(&conv, id).Error; err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	return &conv, nil
}

func (r *Repository) ListConversationsByUser(userID int64, limit int) ([]Conversation, error) {
	var convs []Conversation
	if err := r.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Limit(limit).
		Find(&convs).Error; err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	return convs, nil
}

func (r *Repository) CreateMessage(convID int64, role, content string) (*Message, error) {
	msg := &Message{ConversationID: convID, Role: role, Content: content}
	if err := r.db.Create(msg).Error; err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}
	return msg, nil
}

func (r *Repository) GetMessagesByConversation(convID int64, limit int) ([]Message, error) {
	var msgs []Message
	// Query in chronological order directly so callers receive the natural
	// conversation flow without a client-side reverse. The composite index
	// (conversation_id, created_at) from migration 0017 makes this an index-only
	// scan with a forward scan + LIMIT, avoiding the previous ORDER BY DESC +
	// in-memory reversal.
	if err := r.db.Where("conversation_id = ?", convID).
		Order("created_at ASC").
		Limit(limit).
		Find(&msgs).Error; err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}
	return msgs, nil
}

func (r *Repository) UpdateConversationTitle(convID int64, title string) error {
	return r.db.Model(&Conversation{}).
		Where("id = ?", convID).
		Update("title", title).Error
}

func (r *Repository) CreateVocabulary(userID int64, vietnamese, chineseText, pronunciation string) (*Vocabulary, error) {
	// Single round-trip UPSERT in the common (duplicate) case. The unique
	// index idx_vocabulary_dedup_unique (user_id, vietnamese, chinese_text)
	// backs the ON CONFLICT target; migration 0020 adds it. When the row
	// already exists the INSERT is a no-op and RETURNING yields nothing, so
	// we re-read the canonical row. This collapses the previous SELECT (1 RT)
	// + INSERT (1 RT) sequence and closes the race window where two concurrent
	// corrections for the same word could both pass the pre-check and create
	// a duplicate row.
	vocab := &Vocabulary{
		UserID:        userID,
		Vietnamese:    vietnamese,
		ChineseText:   chineseText,
		Pronunciation: pronunciation,
	}
	var existing Vocabulary
	err := r.db.Raw(`
		INSERT INTO vocabulary (user_id, vietnamese, chinese_text, pronunciation)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, vietnamese, chinese_text) DO NOTHING
		RETURNING id
	`, userID, vietnamese, chineseText, pronunciation).Scan(&existing).Error
	if err != nil {
		return nil, fmt.Errorf("upsert vocabulary: %w", err)
	}
	if existing.ID != 0 {
		vocab.ID = existing.ID
		return vocab, nil
	}
	// Insert was a no-op — row already existed; fetch it.
	if err := r.db.Where("user_id = ? AND vietnamese = ? AND chinese_text = ?", userID, vietnamese, chineseText).First(&existing).Error; err != nil {
		return nil, fmt.Errorf("find vocabulary: %w", err)
	}
	return &existing, nil
}

func (r *Repository) CreateVocabularyFull(userID int64, vietnamese, japanese, english, chineseText, pronunciation, pronunciationJA, pronunciationEN, furigana, pinyin string) (*Vocabulary, error) {
	// Single round-trip UPSERT in the common (duplicate) case. The unique
	// index idx_vocabulary_dedup_full_unique (user_id, vietnamese, japanese,
	// english) backs the ON CONFLICT target; migration 0020 adds it. Same
	// rationale as CreateVocabulary above — collapses two round-trips and
	// closes the concurrent-duplicate race window.
	vocab := &Vocabulary{
		UserID:          userID,
		Vietnamese:      vietnamese,
		Japanese:        japanese,
		English:         english,
		ChineseText:     chineseText,
		Pronunciation:   pronunciation,
		PronunciationJA: pronunciationJA,
		PronunciationEN: pronunciationEN,
		Furigana:        furigana,
		Pinyin:          pinyin,
	}
	var existing Vocabulary
	err := r.db.Raw(`
		INSERT INTO vocabulary
			(user_id, vietnamese, japanese, english, chinese_text, pronunciation,
			 pronunciation_ja, pronunciation_en, furigana, pinyin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, vietnamese, japanese, english) DO NOTHING
		RETURNING id
	`, userID, vietnamese, japanese, english, chineseText, pronunciation,
		pronunciationJA, pronunciationEN, furigana, pinyin).Scan(&existing).Error
	if err != nil {
		return nil, fmt.Errorf("upsert vocabulary full: %w", err)
	}
	if existing.ID != 0 {
		vocab.ID = existing.ID
		return vocab, nil
	}
	// Insert was a no-op — row already existed; fetch it.
	if err := r.db.Where(
		"user_id = ? AND vietnamese = ? AND japanese = ? AND english = ?",
		userID, vietnamese, japanese, english,
	).First(&existing).Error; err != nil {
		return nil, fmt.Errorf("find vocabulary full: %w", err)
	}
	return &existing, nil
}

func (r *Repository) DeleteVocabulary(userID, vocabularyID int64) (bool, error) {
	result := r.db.Where("id = ? AND user_id = ?", vocabularyID, userID).Delete(&Vocabulary{})
	return result.RowsAffected > 0, result.Error
}

func (r *Repository) ListVocabularyByUser(userID int64, limit int) ([]Vocabulary, error) {
	var vocabs []Vocabulary
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&vocabs).Error; err != nil {
		return nil, fmt.Errorf("list vocabulary: %w", err)
	}
	return vocabs, nil
}
