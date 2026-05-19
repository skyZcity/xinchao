package membership

import (
	"fmt"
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

func (h *Handler) GetMembership(c *gin.Context) {
	userID := c.GetInt64("userID")

	status, err := h.service.GetStatus(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取会员信息失败")
		return
	}

	response.Success(c, status)
}

type CheckoutRequest struct {
	SuccessURL string `json:"success_url" binding:"required,url"`
	CancelURL  string `json:"cancel_url" binding:"required,url"`
}

func (h *Handler) CreateCheckout(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	url, err := h.service.CreateCheckoutSession(userID, req.SuccessURL, req.CancelURL)
	if err != nil {
		if err == ErrStripeNotConfigured {
			response.Error(c, http.StatusServiceUnavailable, "支付功能暂未开放")
			return
		}
		response.Error(c, http.StatusInternalServerError, "创建支付会话失败")
		return
	}

	response.Success(c, gin.H{
		"checkout_url": url,
	})
}

func (h *Handler) StripeWebhook(c *gin.Context) {
	payload, err := c.GetRawData()
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	sig := c.GetHeader("Stripe-Signature")
	if err := h.service.HandleWebhook(payload, sig); err != nil {
		fmt.Printf("webhook error: %v\n", err)
		c.Status(http.StatusBadRequest)
		return
	}

	c.Status(http.StatusOK)
}