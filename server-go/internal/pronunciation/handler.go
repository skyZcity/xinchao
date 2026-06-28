package pronunciation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	aiBaseURL string
}

func NewHandler(aiBaseURL string) *Handler {
	return &Handler{aiBaseURL: aiBaseURL}
}

type ScoreRequest struct {
	ExpectedText string `json:"expected_text" binding:"required"`
	UserText     string `json:"user_text" binding:"required"`
}

type ScoreResponse struct {
	Score      float64        `json:"score"`
	Expected   string         `json:"expected"`
	Recognized string         `json:"recognized"`
	Feedback   string         `json:"feedback"`
	Details    []DetailItem   `json:"details"`
}

type DetailItem struct {
	Type       string `json:"type"`
	Expected   string `json:"expected"`
	Recognized string `json:"recognized"`
}

func (h *Handler) Score(c *gin.Context) {
	var req ScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	body, _ := json.Marshal(req)
	resp, err := http.Post(h.aiBaseURL+"/api/pronunciation/score", "application/json", bytes.NewReader(body))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "ai service error")
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		response.Error(c, http.StatusInternalServerError, "pronunciation scoring failed")
		return
	}

	var result ScoreResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		response.Error(c, http.StatusInternalServerError, "parse response failed")
		return
	}

	response.Success(c, result)
}

func (h *Handler) Evaluate(c *gin.Context) {
	file, _, err := c.Request.FormFile("audio")
	if err != nil {
		response.BadRequest(c, "audio file required")
		return
	}
	defer file.Close()

	expectedText := c.PostForm("expected_text")
	if expectedText == "" {
		response.BadRequest(c, "expected_text required")
		return
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("audio", "audio.wav")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "create form failed")
		return
	}
	if _, err := io.Copy(part, file); err != nil {
		response.Error(c, http.StatusInternalServerError, "copy file failed")
		return
	}

	writer.WriteField("expected_text", expectedText)
	writer.WriteField("language", "vi")
	writer.Close()

	resp, err := http.Post(
		h.aiBaseURL+"/api/pronunciation/evaluate",
		writer.FormDataContentType(),
		&buf,
	)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, fmt.Sprintf("ai service error: %v", err))
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		response.Error(c, http.StatusInternalServerError, "pronunciation evaluation failed")
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		response.Error(c, http.StatusInternalServerError, "parse response failed")
		return
	}

	response.Success(c, result)
}
