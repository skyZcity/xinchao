package user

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

func (r *Repository) CreateByEmail(email string) (*User, error) {
	u := &User{Email: &email}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by email: %w", err)
	}
	return u, nil
}

func (r *Repository) CreateByGoogle(googleID, email string) (*User, error) {
	u := &User{GoogleID: googleID, Email: &email}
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

func (r *Repository) GetByWechatID(wechatID string) (*User, error) {
	var u User
	if err := r.db.Where("wechat_id = ?", wechatID).First(&u).Error; err != nil {
		return nil, fmt.Errorf("get user by wechat id: %w", err)
	}
	return &u, nil
}

func (r *Repository) CreateByWechat(wechatID, nickname, avatar string) (*User, error) {
	u := &User{WechatID: &wechatID, Nickname: nickname, Avatar: avatar}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by wechat: %w", err)
	}
	return u, nil
}

func (r *Repository) GetByUsername(username string) (*User, error) {
	var u User
	if err := r.db.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return &u, nil
}

func (r *Repository) CreateByUsername(username, passwordHash, nickname string) (*User, error) {
	u := &User{Username: &username, PasswordHash: passwordHash, Nickname: nickname}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by username: %w", err)
	}
	return u, nil
}

func (r *Repository) BindWechat(userID int64, wechatID string) error {
	return r.db.Model(&User{}).
		Where("id = ? AND wechat_id IS NULL", userID).
		Update("wechat_id", wechatID).Error
}

func (r *Repository) BindAccount(userID int64, username, passwordHash string) error {
	return r.db.Model(&User{}).
		Where("id = ? AND username IS NULL", userID).
		Updates(map[string]interface{}{
			"username":      username,
			"password_hash": passwordHash,
		}).Error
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

// SeedTestAccounts creates test accounts if they don't exist.
// Returns the number of accounts created. Uses a single INSERT...ON CONFLICT
// query instead of one SELECT + one INSERT per account (2N round-trips).
func (r *Repository) SeedTestAccounts(accounts []TestAccount) (int, int, error) {
	if len(accounts) == 0 {
		return 0, 0, nil
	}
	// Build a single INSERT ... ON CONFLICT (username) DO NOTHING query with
	// all rows. The number of rows actually inserted equals the number of
	// affected rows returned by the query.
	valueStrings := make([]string, 0, len(accounts))
	valueArgs := make([]interface{}, 0, len(accounts)*3)
	for _, acc := range accounts {
		valueStrings = append(valueStrings, "(?, ?, ?, 'vi', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)")
		valueArgs = append(valueArgs, acc.Username, acc.PasswordHash, acc.Nickname)
	}
	query := fmt.Sprintf(
		`INSERT INTO "%s" (username, password_hash, nickname, preferred_language, created_at, updated_at)
		 VALUES %s ON CONFLICT (username) DO NOTHING`,
		(&User{}).TableName(),
		strings.Join(valueStrings, ", "),
	)
	res := r.db.Exec(query, valueArgs...)
	if err := res.Error; err != nil {
		return 0, len(accounts), fmt.Errorf("seed test accounts: %w", err)
	}
	inserted := int(res.RowsAffected)
	return inserted, len(accounts), nil
}

type TestAccount struct {
	Username     string
	PasswordHash string
	Nickname     string
}
