package gamification

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetDailyTasks(c *gin.Context) {
	userID := c.GetInt64("userID")

	tasks, err := h.service.GetDailyTasks(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get tasks failed")
		return
	}
	response.Success(c, tasks)
}

func (h *Handler) GetAchievements(c *gin.Context) {
	userID := c.GetInt64("userID")

	achievements, err := h.service.GetAchievements(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get achievements failed")
		return
	}
	response.Success(c, achievements)
}

func (h *Handler) GetPoints(c *gin.Context) {
	userID := c.GetInt64("userID")

	points, err := h.service.GetUserPoints(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get points failed")
		return
	}
	response.Success(c, points)
}
