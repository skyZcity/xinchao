package memory

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByUserID(userID int64) (*LearningProfile, error) {
	var profile LearningProfile
	err := r.db.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *Repository) Upsert(profile *LearningProfile) error {
	var existing LearningProfile
	err := r.db.Where("user_id = ?", profile.UserID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(profile).Error
	}
	if err != nil {
		return err
	}
	existing.Summary = profile.Summary
	existing.Strengths = profile.Strengths
	existing.Weaknesses = profile.Weaknesses
	return r.db.Save(&existing).Error
}
