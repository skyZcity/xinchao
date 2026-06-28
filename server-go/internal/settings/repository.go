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
	err := r.db.Where("user_id = ?", userID).Assign(map[string]interface{}{
		"api_key":  apiKey,
		"base_url": baseURL,
		"model":    model,
	}).FirstOrCreate(s).Error
	if err != nil {
		return nil, fmt.Errorf("upsert llm settings: %w", err)
	}
	return s, nil
}
