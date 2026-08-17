package grammar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/membership"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	aiBaseURL  string
	httpClient *http.Client
	// Optional gamification integration — fires when a user generates exercises
	// for a grammar point (i.e. "learns" the point).
	gamificationSvc *gamification.Service
	membershipSvc   *membership.Service
	// Optional grammar SRS service for spaced-repetition review.
	grammarSvc *Service
}

func NewHandler(aiBaseURL string) *Handler {
	return &Handler{
		aiBaseURL: aiBaseURL,
		// Dedicated client with a tuned connection pool for forwarding exercise
		// generation requests to the AI service. Reuses TCP connections across
		// requests instead of the default Transport's MaxIdleConns=2.
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

// SetGamificationService attaches the gamification service so exercise
// generation fires the "learn_grammar" action.
func (h *Handler) SetGamificationService(g *gamification.Service) {
	h.gamificationSvc = g
}

// SetMembershipService attaches the membership service so the distinct
// grammar-points-learned counter can be maintained.
func (h *Handler) SetMembershipService(m *membership.Service) {
	h.membershipSvc = m
}

// SetGrammarService attaches the grammar SRS service so the handler can
// serve due-grammar queries and record SRS reviews.
func (h *Handler) SetGrammarService(s *Service) {
	h.grammarSvc = s
}

// ListGrammar returns grammar points for a language.
// GET /api/grammar/:lang/points?level=beginner&topic=particles
func (h *Handler) ListGrammar(c *gin.Context) {
	lang := c.Param("lang")
	level := c.Query("level")
	topic := c.Query("topic")

	points := ListFiltered(lang, level, topic)
	if points == nil {
		response.Error(c, http.StatusNotFound, "unsupported language: "+lang)
		return
	}
	response.Success(c, points)
}

// GetGrammar returns a single grammar point.
// GET /api/grammar/:lang/points/:id
func (h *Handler) GetGrammar(c *gin.Context) {
	lang := c.Param("lang")
	id := c.Param("id")

	point := Get(lang, id)
	if point == nil {
		response.Error(c, http.StatusNotFound, "grammar point not found")
		return
	}
	response.Success(c, point)
}

// GenerateExercises generates AI practice exercises for a grammar point.
// POST /api/grammar/:lang/exercises
func (h *Handler) GenerateExercises(c *gin.Context) {
	lang := c.Param("lang")

	var req struct {
		GrammarID string `json:"grammar_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "grammar_id is required")
		return
	}

	point := Get(lang, req.GrammarID)
	if point == nil {
		response.Error(c, http.StatusNotFound, "grammar point not found")
		return
	}

	// Build request for AI service
	type exampleItem struct {
		Target  string `json:"target"`
		Chinese string `json:"chinese"`
		Pinyin  string `json:"pinyin"`
	}
	examples := make([]exampleItem, len(point.Examples))
	for i, ex := range point.Examples {
		examples[i] = exampleItem{Target: ex.Target, Chinese: ex.Chinese, Pinyin: ex.Pinyin}
	}

	aiReq := map[string]interface{}{
		"grammar_id":   point.ID,
		"language":     point.Language,
		"title":        point.Title,
		"pattern":      point.Pattern,
		"explanation":  point.Explanation,
		"examples":     examples,
	}

	body, _ := json.Marshal(aiReq)
	resp, err := h.httpClient.Post(
		h.aiBaseURL+"/api/grammar/exercises",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		response.Error(c, http.StatusBadGateway, "exercise service unavailable")
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		response.Error(c, http.StatusBadGateway, fmt.Sprintf("exercise service returned %d", resp.StatusCode))
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		response.Error(c, http.StatusInternalServerError, "invalid response from exercise service")
		return
	}

	// Fire gamification events for "learning" this grammar point: bump the
	// daily "learn_grammar" task and the distinct grammar-points-learned
	// counter (used by the grammar_10 / grammar_30 badges). Both are best-effort
	// and never fail the user's request.
	userID := c.GetInt64("userID")
	if h.gamificationSvc != nil {
		_, _, _, _ = h.gamificationSvc.RecordAction(userID, "learn_grammar")
	}
	if h.membershipSvc != nil {
		if err := h.membershipSvc.LearnGrammarPoint(userID, point.ID); err != nil {
			log.Printf("learn grammar point (userID=%d, grammar=%s): %v", userID, point.ID, err)
		}
	}

	response.Success(c, result)
}

// GetDueGrammar returns grammar points due for review for the authenticated user.
// GET /api/grammar/:lang/due?limit=20
func (h *Handler) GetDueGrammar(c *gin.Context) {
	if h.grammarSvc == nil {
		response.Error(c, http.StatusServiceUnavailable, "grammar SRS not configured")
		return
	}
	userID := c.GetInt64("userID")

	limit := 20
	if l := c.Query("limit"); l != "" {
		if n, err := fmt.Sscanf(l, "%d", &limit); err == nil && n == 1 {
			if limit <= 0 {
				limit = 20
			}
			if limit > 100 {
				limit = 100
			}
		}
	}

	points, err := h.grammarSvc.GetDuePoints(userID, limit)
	if err != nil {
		log.Printf("grammar due points (userID=%d): %v", userID, err)
		response.Error(c, http.StatusInternalServerError, "failed to fetch due grammar points")
		return
	}
	response.Success(c, points)
}

// SubmitGrammarReview records an SRS review for a grammar point.
// POST /api/grammar/:lang/review
func (h *Handler) SubmitGrammarReview(c *gin.Context) {
	if h.grammarSvc == nil {
		response.Error(c, http.StatusServiceUnavailable, "grammar SRS not configured")
		return
	}
	userID := c.GetInt64("userID")

	var req struct {
		GrammarID string `json:"grammar_id" binding:"required"`
		Quality   int    `json:"quality" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "grammar_id and quality (0-5) are required")
		return
	}
	if req.Quality < 0 || req.Quality > 5 {
		response.BadRequest(c, "quality must be 0-5")
		return
	}

	// Verify the grammar point exists in the catalog.
	point := Get(c.Param("lang"), req.GrammarID)
	if point == nil {
		response.Error(c, http.StatusNotFound, "grammar point not found")
		return
	}

	review, err := h.grammarSvc.SubmitReview(userID, req.GrammarID, req.Quality)
	if err != nil {
		log.Printf("grammar review submit (userID=%d, grammar=%s): %v", userID, req.GrammarID, err)
		response.Error(c, http.StatusInternalServerError, "failed to record review")
		return
	}
	response.Success(c, review)
}
