package pronunciation

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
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
		// Dedicated client with a tuned connection pool for proxying audio
		// (transcription, evaluation) and TTS requests to the AI service.
		// TTS in particular is called frequently — every play-button click
		// during chat — so reusing TCP connections matters. The default
		// Transport's MaxIdleConns=2 would force repeated TCP+TLS handshakes
		// under concurrent load.
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

const maxAudioBytes = 10 << 20

func normalizeLanguage(value string) (string, bool) {
	switch value {
	case "vi", "ja", "en":
		return value, true
	default:
		return "", false
	}
}

type ScoreRequest struct {
	ExpectedText string `json:"expected_text" binding:"required"`
	UserText     string `json:"user_text" binding:"required"`
}

type ScoreResponse struct {
	Score      float64      `json:"score"`
	Expected   string       `json:"expected"`
	Recognized string       `json:"recognized"`
	Feedback   string       `json:"feedback"`
	Details    []DetailItem `json:"details"`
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
	resp, err := h.httpClient.Post(h.aiBaseURL+"/api/pronunciation/score", "application/json", bytes.NewReader(body))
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
	h.proxyAudio(c, "/api/pronunciation/evaluate", true)
}

func (h *Handler) Transcribe(c *gin.Context) {
	h.proxyAudio(c, "/api/pronunciation/transcribe", false)
}

func (h *Handler) proxyAudio(c *gin.Context, path string, requireExpected bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAudioBytes+(1<<20))
	file, header, err := c.Request.FormFile("audio")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			response.Error(c, http.StatusRequestEntityTooLarge, "audio file too large")
			return
		}
		response.BadRequest(c, "audio file required")
		return
	}
	defer file.Close()

	extension := strings.ToLower(filepath.Ext(header.Filename))
	switch extension {
	case ".mp3", ".aac", ".m4a", ".wav":
	default:
		response.BadRequest(c, "unsupported audio format")
		return
	}

	language, ok := normalizeLanguage(c.PostForm("language"))
	if !ok {
		response.BadRequest(c, "language must be vi, ja, or en")
		return
	}
	expectedText := strings.TrimSpace(c.PostForm("expected_text"))
	if requireExpected && expectedText == "" {
		response.BadRequest(c, "expected_text required")
		return
	}

	// Stream the multipart body to the AI service instead of buffering the
	// entire audio file (up to ~26 MB) in memory.
	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)
	contentType := writer.FormDataContentType()

	go func() {
		part, err := writer.CreateFormFile("audio", header.Filename)
		if err == nil {
			_, err = io.Copy(part, file)
		}
		if err == nil && requireExpected {
			_ = writer.WriteField("expected_text", expectedText)
		}
		if err == nil {
			_ = writer.WriteField("language", language)
		}
		// Close the writer (and thus the pipe) on completion so the HTTP
		// client knows the body has ended.
		_ = writer.Close()
		_ = pw.CloseWithError(err)
	}()

	resp, err := h.httpClient.Post(
		h.aiBaseURL+path,
		contentType,
		pr,
	)
	if err != nil {
		pr.Close() // unblock the producer goroutine so it can exit
		response.Error(c, http.StatusInternalServerError, fmt.Sprintf("ai service error: %v", err))
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		response.Error(c, http.StatusBadGateway, "speech service failed")
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		response.Error(c, http.StatusInternalServerError, "parse response failed")
		return
	}

	response.Success(c, result)
}

type TTSRequest struct {
	Text     string `json:"text" binding:"required,max=500"`
	Language string `json:"language" binding:"required"`
}

func (h *Handler) TTS(c *gin.Context) {
	var req TTSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "text and language are required")
		return
	}
	if _, ok := normalizeLanguage(req.Language); !ok {
		response.BadRequest(c, "language must be vi, ja, or en")
		return
	}
	body, _ := json.Marshal(req)
	resp, err := h.httpClient.Post(h.aiBaseURL+"/api/pronunciation/tts", "application/json", bytes.NewReader(body))
	if err != nil {
		response.Error(c, http.StatusBadGateway, "speech service unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		response.Error(c, http.StatusBadGateway, "speech synthesis failed")
		return
	}
	c.Header("Content-Type", "audio/mpeg")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, io.LimitReader(resp.Body, 5<<20))
}
