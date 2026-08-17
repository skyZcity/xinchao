package settings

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

func (r *Repository) GetByUserID(userID int64) (*UserLLMSettings, error) {
	var s UserLLMSettings
	if err := r.db.Where("user_id = ?", userID).First(&s).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return &UserLLMSettings{UserID: userID}, nil
		}
		return nil, fmt.Errorf("get llm settings: %w", err)
	}
	return &s, nil
}

func (r *Repository) Upsert(userID int64, apiKey, baseURL, model string) (*UserLLMSettings, error) {
	s := &UserLLMSettings{
		UserID:  userID,
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   model,
	}
	// Single-round-trip UPSERT. FirstOrCreate+Assign only applies Assign on
	// INSERT, so updates to an existing row were silently dropped.
	err := r.db.Exec(
		`INSERT INTO user_llm_settings (user_id, api_key, base_url, model)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT (user_id) DO UPDATE
		 SET api_key = EXCLUDED.api_key,
		     base_url = EXCLUDED.base_url,
		     model = EXCLUDED.model`,
		userID, apiKey, baseURL, model,
	).Error
	if err != nil {
		return nil, fmt.Errorf("upsert llm settings: %w", err)
	}
	// Reload so the caller gets the persisted struct (incl. generated ID).
	if err := r.db.Where("user_id = ?", userID).First(s).Error; err != nil {
		return nil, fmt.Errorf("upsert llm settings: %w", err)
	}
	return s, nil
}
