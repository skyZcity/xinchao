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
	if err := r.db.Where("conversation_id = ?", convID).
		Order("created_at DESC").
		Limit(limit).
		Find(&msgs).Error; err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}
	// Reverse to get chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

func (r *Repository) UpdateConversationTitle(convID int64, title string) error {
	return r.db.Model(&Conversation{}).
		Where("id = ?", convID).
		Update("title", title).Error
}

func (r *Repository) CreateVocabulary(userID int64, vietnamese, chineseText, pronunciation string) (*Vocabulary, error) {
	// Deduplicate: the auto-save-from-correction path fires on every chat
	// message that contains a correction, so the same word can be presented
	// many times. Skip the insert if the user already has this entry.
	var existing Vocabulary
	err := r.db.Where("user_id = ? AND vietnamese = ? AND chinese_text = ?", userID, vietnamese, chineseText).First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("find vocabulary: %w", err)
	}

	vocab := &Vocabulary{
		UserID:        userID,
		Vietnamese:    vietnamese,
		ChineseText:   chineseText,
		Pronunciation: pronunciation,
	}
	if err := r.db.Create(vocab).Error; err != nil {
		return nil, fmt.Errorf("create vocabulary: %w", err)
	}
	return vocab, nil
}

func (r *Repository) CreateVocabularyFull(userID int64, vietnamese, japanese, english, chineseText, pronunciation, pronunciationJA, pronunciationEN, furigana, pinyin string) (*Vocabulary, error) {
	var existing Vocabulary
	err := r.db.Where(
		"user_id = ? AND vietnamese = ? AND japanese = ? AND english = ?",
		userID, vietnamese, japanese, english,
	).First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("find vocabulary: %w", err)
	}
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
	if err := r.db.Create(vocab).Error; err != nil {
		return nil, fmt.Errorf("create vocabulary: %w", err)
	}
	return vocab, nil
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
