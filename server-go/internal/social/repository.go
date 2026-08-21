package social

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ── Streak Freezes ──────────────────────────────────────────────────────────

// CreateFreeze purchases a new streak freeze for the given date. Returns
// gorm.ErrRecordNotFound conflict (via the partial unique index) if the user
// already has an unused freeze for that date.
func (r *Repository) CreateFreeze(f *StreakFreeze) error {
	if err := r.db.Create(f).Error; err != nil {
		return fmt.Errorf("create streak freeze: %w", err)
	}
	return nil
}

// GetUnusedFreezeForDate returns an unused freeze covering the given date, or
// nil if none exists. Used by the streak calculation to preserve streaks.
func (r *Repository) GetUnusedFreezeForDate(userID int64, date time.Time) (*StreakFreeze, error) {
	var f StreakFreeze
	err := r.db.Where("user_id = ? AND freeze_date = ? AND used = FALSE",
		userID, date.Format("2006-01-02")).First(&f).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get unused freeze: %w", err)
	}
	return &f, nil
}

// ConsumeFreeze marks an unused freeze for a date as used.
func (r *Repository) ConsumeFreeze(id int64) error {
	return r.db.Model(&StreakFreeze{}).
		Where("id = ? AND used = FALSE", id).
		Update("used", true).Error
}

// ListFreezes returns the user's freezes, most recent first.
func (r *Repository) ListFreezes(userID int64, limit int) ([]StreakFreeze, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var fs []StreakFreeze
	if err := r.db.Where("user_id = ?", userID).
		Order("freeze_date DESC").
		Limit(limit).
		Find(&fs).Error; err != nil {
		return nil, fmt.Errorf("list streak freezes: %w", err)
	}
	return fs, nil
}

// CountUnusedFreezes returns how many unused freezes the user currently holds.
func (r *Repository) CountUnusedFreezes(userID int64) (int64, error) {
	var count int64
	err := r.db.Model(&StreakFreeze{}).
		Where("user_id = ? AND used = FALSE", userID).
		Count(&count).Error
	return count, err
}

// ── Weekly Challenges ───────────────────────────────────────────────────────

// UpsertChallenge creates or updates a weekly challenge. If a challenge for
// the same (user, week_start, type) exists, its target/reward are updated.
func (r *Repository) UpsertChallenge(c *WeeklyChallenge) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "week_start"}, {Name: "challenge_type"}},
		DoUpdates: clause.AssignmentColumns([]string{"target", "reward", "week_end"}),
	}).Create(c).Error
}

// GetChallenge returns a specific challenge by id.
func (r *Repository) GetChallenge(id int64) (*WeeklyChallenge, error) {
	var c WeeklyChallenge
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, fmt.Errorf("get weekly challenge: %w", err)
	}
	return &c, nil
}

// ListChallenges returns challenges for the given user, most recent week first.
func (r *Repository) ListChallenges(userID int64, limit int) ([]WeeklyChallenge, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	var cs []WeeklyChallenge
	if err := r.db.Where("user_id = ?", userID).
		Order("week_start DESC, created_at DESC").
		Limit(limit).
		Find(&cs).Error; err != nil {
		return nil, fmt.Errorf("list weekly challenges: %w", err)
	}
	return cs, nil
}

// GetActiveChallenge returns an un-claimed challenge for (user, week_start, type).
func (r *Repository) GetActiveChallenge(userID int64, weekStart time.Time, challengeType string) (*WeeklyChallenge, error) {
	var c WeeklyChallenge
	err := r.db.Where("user_id = ? AND week_start = ? AND challenge_type = ? AND claimed = FALSE",
		userID, weekStart.Format("2006-01-02"), challengeType).
		First(&c).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active challenge: %w", err)
	}
	return &c, nil
}

// UpdateChallengeProgress sets the progress counter for a challenge.
func (r *Repository) UpdateChallengeProgress(id int64, progress int) error {
	return r.db.Model(&WeeklyChallenge{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"progress":  progress,
			"completed": progress > 0, // flagged; actual completion checked at claim time
		}).Error
}

// ClaimChallenge marks a challenge as claimed. Caller must verify completion.
func (r *Repository) ClaimChallenge(id int64) error {
	return r.db.Model(&WeeklyChallenge{}).
		Where("id = ? AND claimed = FALSE", id).
		Updates(map[string]interface{}{"claimed": true}).Error
}

// ── Friendships ─────────────────────────────────────────────────────────────

// SendFriendRequest creates a pending friend request. Returns error if a
// request (in either direction) already exists.
func (r *Repository) SendFriendRequest(requesterID, addresseeID int64) error {
	f := Friendship{RequesterID: requesterID, AddresseeID: addresseeID, Status: FriendshipPending}
	if err := r.db.Create(&f).Error; err != nil {
		return fmt.Errorf("send friend request: %w", err)
	}
	return nil
}

// AcceptFriendRequest marks a pending request as accepted.
func (r *Repository) AcceptFriendRequest(requesterID, addresseeID int64) error {
	return r.db.Model(&Friendship{}).
		Where("requester_id = ? AND addressee_id = ? AND status = ?",
			requesterID, addresseeID, FriendshipPending).
		Update("status", FriendshipAccepted).Error
}

// DeclineFriendRequest deletes a pending incoming request.
func (r *Repository) DeclineFriendRequest(requesterID, addresseeID int64) error {
	return r.db.Where("requester_id = ? AND addressee_id = ? AND status = ?",
		requesterID, addresseeID, "pending").Delete(&Friendship{}).Error
}

// GetIncomingRequests returns pending requests addressed to the user, along
// with the requester's basic profile.
func (r *Repository) GetIncomingRequests(userID int64) ([]Friendship, error) {
	var fs []Friendship
	if err := r.db.Where("addressee_id = ? AND status = ?", userID, FriendshipPending).
		Find(&fs).Error; err != nil {
		return nil, fmt.Errorf("get incoming requests: %w", err)
	}
	return fs, nil
}

// GetOutgoingRequests returns pending requests sent by the user.
func (r *Repository) GetOutgoingRequests(userID int64) ([]Friendship, error) {
	var fs []Friendship
	if err := r.db.Where("requester_id = ? AND status = ?", userID, FriendshipPending).
		Find(&fs).Error; err != nil {
		return nil, fmt.Errorf("get outgoing requests: %w", err)
	}
	return fs, nil
}

// GetMutualFriends returns accepted friendships where the user is either
// requester or addressee. Each mutual friend appears once.
func (r *Repository) GetMutualFriends(userID int64) ([]int64, error) {
	var ids []int64
	// User is the addressee (others who sent requests that user accepted).
	var asAddressee []Friendship
	if err := r.db.Where("addressee_id = ? AND status = ?", userID, FriendshipAccepted).
		Find(&asAddressee).Error; err != nil {
		return nil, err
	}
	// User is the requester (requests user sent that were accepted).
	var asRequester []Friendship
	if err := r.db.Where("requester_id = ? AND status = ?", userID, FriendshipAccepted).
		Find(&asRequester).Error; err != nil {
		return nil, err
	}
	seen := map[int64]bool{userID: true}
	for _, f := range asAddressee {
		if !seen[f.RequesterID] {
			ids = append(ids, f.RequesterID)
			seen[f.RequesterID] = true
		}
	}
	for _, f := range asRequester {
		if !seen[f.AddresseeID] {
			ids = append(ids, f.AddresseeID)
			seen[f.AddresseeID] = true
		}
	}
	return ids, nil
}

// HasFriendshipBetween returns true if any friendship row exists between the
// two users (in either direction, any status).
func (r *Repository) HasFriendshipBetween(a, b int64) bool {
	var count int64
	r.db.Model(&Friendship{}).
		Where("(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
			a, b, b, a).
		Count(&count)
	return count > 0
}
