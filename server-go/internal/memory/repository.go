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
	// Single round-trip: INSERT ... ON CONFLICT (user_id) DO UPDATE. The
	// learning_profiles table has user_id BIGINT NOT NULL UNIQUE (migration
	// 003), so the conflict target is well-defined. Previously this was
	// GetByUserID (SELECT, 1 RT) + Create or Save (1 RT) = 2 round-trips with
	// a read-modify-write race window between the SELECT and the write.
	return r.db.Raw(`
		INSERT INTO learning_profiles (user_id, summary, strengths, weaknesses)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET
			summary    = EXCLUDED.summary,
			strengths  = EXCLUDED.strengths,
			weaknesses = EXCLUDED.weaknesses,
			updated_at = NOW()
	`, profile.UserID, profile.Summary, profile.Strengths, profile.Weaknesses).Error
}
