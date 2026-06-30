package http

import (
	"github.com/gin-gonic/gin"

	hctx "vendor-app/internal/infra/hctx"

	"vendor-app/internal/organization/domain"
	"vendor-app/internal/organization/service"
)

type EmployeeHandler struct {
	svc service.EmployeeService
}

func NewEmployeeHandler(svc service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	var input domain.CreateEmployeeInput

	if err := c.ShouldBindJSON(&input); err != nil {
		hctx.BadRequest(c, "Invalid request body")
		return
	}

	res, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		hctx.BadRequest(c, err.Error())
		return
	}

	hctx.RespondCreated(c, gin.H{
		"employee": res,
		"message":  "employee created successfully",
	}, nil)
}

func (h *EmployeeHandler) GetAll(c *gin.Context) {
	employees, err := h.svc.GetAll(c.Request.Context())
	hctx.Respond(c, employees, err)
}

func (h *EmployeeHandler) GetByID(c *gin.Context) {
	emp, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	hctx.Respond(c, emp, err)
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	var input domain.UpdateEmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		hctx.BadRequest(c, err.Error())
		return
	}

	emp, err := h.svc.Update(c.Request.Context(), c.Param("id"), input)
	hctx.Respond(c, emp, err)
}

func (h *EmployeeHandler) Delete(c *gin.Context) {
	err := h.svc.Delete(c.Request.Context(), c.Param("id"))
	hctx.Respond(c, gin.H{
		"message": "employee deleted successfully",
	}, err)
}
