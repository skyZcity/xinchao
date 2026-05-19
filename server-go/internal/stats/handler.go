package stats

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

func (h *Handler) GetSummary(c *gin.Context) {
	userID := c.GetInt64("userID")

	summary, err := h.service.GetSummary(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取统计失败")
		return
	}

	response.Success(c, summary)
}

func (h *Handler) GetDailyStats(c *gin.Context) {
	userID := c.GetInt64("userID")
	daysStr := c.DefaultQuery("days", "7")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		days = 7
	}
	if days > 30 {
		days = 30
	}

	stats, err := h.service.GetDailyStats(userID, days)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取统计失败")
		return
	}

	response.Success(c, stats)
}