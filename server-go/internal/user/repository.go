package user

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

func (r *Repository) CreateByEmail(email string) (*User, error) {
	u := &User{Email: email}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by email: %w", err)
	}
	return u, nil
}

func (r *Repository) CreateByGoogle(googleID, email string) (*User, error) {
	u := &User{GoogleID: googleID, Email: email}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by google: %w", err)
	}
	return u, nil
}

func (r *Repository) GetByEmail(email string) (*User, error) {
	var u User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

func (r *Repository) GetByGoogleID(googleID string) (*User, error) {
	var u User
	if err := r.db.Where("google_id = ?", googleID).First(&u).Error; err != nil {
		return nil, fmt.Errorf("get user by google id: %w", err)
	}
	return &u, nil
}

func (r *Repository) GetByID(id int64) (*User, error) {
	var u User
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &u, nil
}

func (r *Repository) Update(u *User) error {
	return r.db.Save(u).Error
}