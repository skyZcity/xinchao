package knowledge

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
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
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}

	source, err := h.service.GetSource(id)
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
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}

	if err := h.service.DeleteSource(id); err != nil {
		response.Error(c, http.StatusInternalServerError, "delete source failed")
		return
	}
	response.Success(c, gin.H{"message": "deleted"})
}

type ImportContentRequest struct {
	SourceID int64  `json:"source_id" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

func (h *Handler) ImportContent(c *gin.Context) {
	var req ImportContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if err := h.service.ImportContent(req.SourceID, req.Content); err != nil {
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

	chunks, err := h.service.Search(req.Query, userID, req.Limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "search failed")
		return
	}
	response.Success(c, chunks)
}
