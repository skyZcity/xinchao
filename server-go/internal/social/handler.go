package social

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

// Handler serves retention & social HTTP endpoints.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ── Streak Freeze ───────────────────────────────────────────────────────────

// BuyFreeze handles POST /api/social/freeze — spend points to buy a freeze.
func (h *Handler) BuyFreeze(c *gin.Context) {
	userID := c.GetInt64("userID")
	points, level, err := h.svc.BuyFreeze(userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, gin.H{"points": points, "level": level, "freeze_date": timeNowDate()})
}

// GetFreezes handles GET /api/social/freezes — list owned freezes.
func (h *Handler) GetFreezes(c *gin.Context) {
	userID := c.GetInt64("userID")
	freezes, err := h.svc.repo.ListFreezes(userID, 20)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询冻结卡失败")
		return
	}
	count, _ := h.svc.repo.CountUnusedFreezes(userID)
	response.Success(c, gin.H{"freezes": freezes, "unused_count": count})
}

// ── Weekly Challenges ───────────────────────────────────────────────────────

// CreateChallenge handles POST /api/social/weekly-challenge — set a weekly goal.
func (h *Handler) CreateChallenge(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req struct {
		ChallengeType string `json:"challenge_type" binding:"required"`
		Target        int    `json:"target" binding:"required"`
		Reward        int    `json:"reward" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "challenge_type, target, reward 为必填项")
		return
	}
	if err := h.svc.CreateChallenge(userID, req.ChallengeType, req.Target, req.Reward); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, gin.H{"status": "ok"})
}

// ListChallenges handles GET /api/social/weekly-challenges.
func (h *Handler) ListChallenges(c *gin.Context) {
	userID := c.GetInt64("userID")
	cs, err := h.svc.repo.ListChallenges(userID, 10)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询周挑战失败")
		return
	}
	// Sync progress for active (this week's) challenges.
	for i := range cs {
		if !cs[i].Claimed && !cs[i].Completed {
			_, _ = h.svc.SyncChallengeProgress(&cs[i])
		}
	}
	response.Success(c, gin.H{"challenges": cs})
}

// ClaimChallenge handles POST /api/social/weekly-challenge/:id/claim.
func (h *Handler) ClaimChallenge(c *gin.Context) {
	userID := c.GetInt64("userID")
	id, err := parseInt64Param(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid challenge id")
		return
	}
	points, level, err := h.svc.ClaimChallenge(userID, id)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, gin.H{"points": points, "level": level})
}

// ── Friends ─────────────────────────────────────────────────────────────────

// SendFriendRequest handles POST /api/social/friends/request.
func (h *Handler) SendFriendRequest(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req struct {
		AddresseeID int64 `json:"addressee_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "addressee_id 为必填项")
		return
	}
	if err := h.svc.SendFriendRequest(userID, req.AddresseeID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, gin.H{"status": "ok"})
}

// AcceptFriendRequest handles POST /api/social/friends/accept.
func (h *Handler) AcceptFriendRequest(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req struct {
		RequesterID int64 `json:"requester_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "requester_id 为必填项")
		return
	}
	if err := h.svc.AcceptFriendRequest(req.RequesterID, userID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, gin.H{"status": "ok"})
}

// DeclineFriendRequest handles POST /api/social/friends/decline.
func (h *Handler) DeclineFriendRequest(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req struct {
		RequesterID int64 `json:"requester_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "requester_id 为必填项")
		return
	}
	if err := h.svc.DeclineFriendRequest(req.RequesterID, userID); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, gin.H{"status": "ok"})
}

// ListFriendRequests handles GET /api/social/friends/requests (incoming pending).
func (h *Handler) ListFriendRequests(c *gin.Context) {
	userID := c.GetInt64("userID")
	fs, err := h.svc.repo.GetIncomingRequests(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询好友请求失败")
		return
	}
	// Enrich with requester profiles.
	type requestView struct {
		Friendship
		RequesterUsername string `json:"requester_username"`
		RequesterNickname string `json:"requester_nickname"`
	}
	var views []requestView
	for _, f := range fs {
		u, _ := h.svc.userRepo.GetByID(f.RequesterID)
		rv := requestView{Friendship: f}
		if u != nil {
			rv.RequesterNickname = u.Nickname
			if u.Username != nil {
				rv.RequesterUsername = *u.Username
			}
		}
		views = append(views, rv)
	}
	response.Success(c, gin.H{"requests": views})
}

// ListFriends handles GET /api/social/friends (mutual accepted).
func (h *Handler) ListFriends(c *gin.Context) {
	userID := c.GetInt64("userID")
	friendIDs, err := h.svc.repo.GetMutualFriends(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询好友列表失败")
		return
	}
	type friendView struct {
		UserID   int64  `json:"user_id"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
	}
	var views []friendView
	for _, id := range friendIDs {
		u, _ := h.svc.userRepo.GetByID(id)
		if u == nil {
			continue
		}
		username := ""
		if u.Username != nil {
			username = *u.Username
		}
		views = append(views, friendView{UserID: id, Username: username, Nickname: u.Nickname})
	}
	response.Success(c, gin.H{"friends": views, "count": len(views)})
}

// ── Leaderboard ─────────────────────────────────────────────────────────────

// GetLeaderboard handles GET /api/social/leaderboard.
func (h *Handler) GetLeaderboard(c *gin.Context) {
	userID := c.GetInt64("userID")
	entries, myRank, err := h.svc.GetLeaderboard(userID, 20)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询排行榜失败")
		return
	}
	response.Success(c, gin.H{"entries": entries, "my_rank": myRank})
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func timeNowDate() string {
	return time.Now().Truncate(24 * time.Hour).Format("2006-01-02")
}

func parseInt64Param(c *gin.Context, key string) (int64, error) {
	var id int64
	_, err := fmt.Sscanf(c.Param(key), "%d", &id)
	return id, err
}
