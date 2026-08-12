package knowledge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

// maxImportBodyBytes caps the size of an uploaded PDF before we forward it to
// the AI service. The AI service enforces its own (lower) limit, but capping
// here avoids buffering a multi-hundred-megabyte file into Go process memory.
const maxImportBodyBytes = 20 << 20 // 20 MB

type Handler struct {
	service    *Service
	aiBaseURL  string
	httpClient *http.Client
}

func NewHandler(service *Service, aiBaseURL string) *Handler {
	return &Handler{
		service:   service,
		aiBaseURL: aiBaseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type CreateSourceRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	SourceType  string `json:"source_type"`
	Language    string `json:"language"`
}

func (h *Handler) CreateSource(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req CreateSourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if req.SourceType == "" {
		req.SourceType = "text"
	}
	if req.Language == "" {
		req.Language = "vi"
	}

	source, err := h.service.CreateSource(userID, req.Title, req.Description, req.SourceType, req.Language)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "create source failed")
		return
	}
	response.Success(c, source)
}

func (h *Handler) GetSource(c *gin.Context) {
	userID := c.GetInt64("userID")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}

	source, err := h.service.GetSource(id, userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "source not found")
		return
	}
	response.Success(c, source)
}

func (h *Handler) ListSources(c *gin.Context) {
	userID := c.GetInt64("userID")

	sources, err := h.service.ListSources(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list sources failed")
		return
	}
	response.Success(c, sources)
}

func (h *Handler) DeleteSource(c *gin.Context) {
	userID := c.GetInt64("userID")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}

	if err := h.service.DeleteSource(id, userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "delete source failed")
		return
	}
	response.Success(c, gin.H{"message": "deleted"})
}

type ImportContentRequest struct {
	SourceID int64  `json:"source_id" binding:"required"`
	Content  string `json:"content" binding:"required,max=100000"`
}

func (h *Handler) ImportContent(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req ImportContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if err := h.service.ImportContent(req.SourceID, userID, req.Content); err != nil {
		response.Error(c, http.StatusInternalServerError, "import failed")
		return
	}
	response.Success(c, gin.H{"message": "imported"})
}

type SearchRequest struct {
	Query string `json:"query" binding:"required"`
	Limit int    `json:"limit"`
}

func (h *Handler) Search(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if req.Limit <= 0 {
		req.Limit = 5
	}
	if req.Limit > 20 {
		req.Limit = 20
	}

	chunks, err := h.service.Search(req.Query, userID, req.Limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "search failed")
		return
	}
	response.Success(c, chunks)
}

func (h *Handler) ImportFromPDF(c *gin.Context) {
	userID := c.GetInt64("userID")
	sourceIDStr := c.PostForm("source_id")
	sourceID, err := strconv.ParseInt(sourceIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid source_id")
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "PDF file required")
		return
	}
	defer file.Close()

	if header.Size > maxImportBodyBytes {
		response.BadRequest(c, fmt.Sprintf("PDF file too large (max %d MB)", maxImportBodyBytes>>20))
		return
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", "document.pdf")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "create form failed")
		return
	}
	if _, err := io.CopyN(part, file, maxImportBodyBytes+1); err != nil {
		response.Error(c, http.StatusInternalServerError, "copy file failed")
		return
	}
	writer.Close()

	resp, err := h.httpClient.Post(
		h.aiBaseURL+"/api/knowledge/parse-pdf",
		writer.FormDataContentType(),
		&buf,
	)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, fmt.Sprintf("ai service error: %v", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		response.Error(c, http.StatusInternalServerError, fmt.Sprintf("parse PDF failed: %s", string(respBody)))
		return
	}

	var result struct {
		Text   string `json:"text"`
		Length int    `json:"length"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		response.Error(c, http.StatusInternalServerError, "parse response failed")
		return
	}

	if result.Text == "" {
		response.BadRequest(c, "PDF contains no text")
		return
	}

	if err := h.service.ImportContent(sourceID, userID, result.Text); err != nil {
		response.Error(c, http.StatusInternalServerError, "import failed")
		return
	}

	response.Success(c, gin.H{
		"message":     "PDF imported successfully",
		"text_length": result.Length,
	})
}

func (h *Handler) ImportFromURL(c *gin.Context) {
	userID := c.GetInt64("userID")
	sourceIDStr := c.PostForm("source_id")
	sourceID, err := strconv.ParseInt(sourceIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid source_id")
		return
	}

	url := c.PostForm("url")
	if url == "" {
		response.BadRequest(c, "url required")
		return
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	writer.WriteField("url", url)
	writer.Close()

	resp, err := h.httpClient.Post(
		h.aiBaseURL+"/api/knowledge/parse-url",
		writer.FormDataContentType(),
		&buf,
	)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, fmt.Sprintf("ai service error: %v", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		response.Error(c, http.StatusInternalServerError, fmt.Sprintf("parse URL failed: %s", string(respBody)))
		return
	}

	var result struct {
		Text   string `json:"text"`
		Length int    `json:"length"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		response.Error(c, http.StatusInternalServerError, "parse response failed")
		return
	}

	if result.Text == "" {
		response.BadRequest(c, "URL contains no text")
		return
	}

	if err := h.service.ImportContent(sourceID, userID, result.Text); err != nil {
		response.Error(c, http.StatusInternalServerError, "import failed")
		return
	}

	response.Success(c, gin.H{
		"message":     "URL imported successfully",
		"text_length": result.Length,
	})
}

func (h *Handler) GetStats(c *gin.Context) {
	userID := c.GetInt64("userID")

	sources, err := h.service.ListSources(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get stats failed")
		return
	}

	totalSources := len(sources)
	totalChunks := 0
	for _, s := range sources {
		totalChunks += s.ChunkCount
	}

	response.Success(c, gin.H{
		"total_sources": totalSources,
		"total_chunks":  totalChunks,
		"sources":       sources,
	})
}
