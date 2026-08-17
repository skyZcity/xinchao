package course

import (
	"bytes"
	"encoding/json"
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
		// Dedicated client with a tuned connection pool for forwarding course
		// generation requests to the AI service. Reuses TCP connections across
		// requests instead of the default Transport's MaxIdleConns=2.
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

type GenerateRequest struct {
	Topic       string `json:"topic" binding:"required,max=200"`
	Level       string `json:"level"`
	LessonCount int    `json:"lesson_count"`
}

func (h *Handler) Generate(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if req.Level == "" {
		req.Level = "beginner"
	}
	if req.LessonCount <= 0 {
		req.LessonCount = 5
	}
	if req.LessonCount > 10 {
		req.LessonCount = 10
	}

	body, _ := json.Marshal(req)
	resp, err := h.httpClient.Post(h.aiBaseURL+"/api/course/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "ai service error")
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		response.Error(c, http.StatusInternalServerError, "course generation failed")
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		response.Error(c, http.StatusInternalServerError, "parse response failed")
		return
	}

	response.Success(c, result)
}
