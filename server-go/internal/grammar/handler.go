package grammar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	aiBaseURL  string
	httpClient *http.Client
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
	response.Success(c, result)
}
