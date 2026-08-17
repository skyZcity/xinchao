package learn

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

// Handler serves the unified learning-path endpoint.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// GetLearningPath returns GET /api/learn/path — the user's cross-module
// learning path: completed modules, recommended next step, today's todo, and
// AI-detected weak points with remediation recommendations.
func (h *Handler) GetLearningPath(c *gin.Context) {
	userID := c.GetInt64("userID")

	path, err := h.svc.GetLearningPath(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取学习路径失败")
		return
	}

	response.Success(c, path)
}
