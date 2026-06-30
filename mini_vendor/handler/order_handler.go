package handler

import (
	"github.com/gin-gonic/gin"

	"pgxpostgress/domain"
	"pgxpostgress/infra/hctx"
	"pgxpostgress/service"
)

type OrderHandler struct {
	svc service.OrderService
}

func NewOrderHandler(s service.OrderService) *OrderHandler {
	return &OrderHandler{svc: s}
}

func (h *OrderHandler) Create(c *gin.Context) {
	_, ok := hctx.ExtractRequestCtx(c)
	if !ok {
		hctx.Unauthorized(c, "Unauthorized")
		return
	}

	var order domain.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		hctx.BadRequest(c, "Invalid request body")
		return
	}

	err := h.svc.Create(c.Request.Context(), &order)
	hctx.RespondCreated(c, order, err)
}

func (h *OrderHandler) Get(c *gin.Context) {
	id := c.Param("id")

	order, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		hctx.NotFound(c, "Order not found")
		return
	}

	hctx.RespondOK(c, order)
}

func (h *OrderHandler) List(c *gin.Context) {
	orders, err := h.svc.List(c.Request.Context())
	if err != nil {
		hctx.InternalServerError(c, err.Error())
		return
	}

	hctx.RespondOK(c, domain.PaginatedResponse{
		Items: orders,
		Total: len(orders),
	})
}

func (h *OrderHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		hctx.BadRequest(c, "Invalid request body")
		return
	}

	err := h.svc.Update(c.Request.Context(), id, req.Status)
	hctx.RespondOK(c, gin.H{
		"updated": err == nil,
	})
}

func (h *OrderHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	err := h.svc.Delete(c.Request.Context(), id)
	hctx.RespondOK(c, gin.H{
		"deleted": err == nil,
	})
}
