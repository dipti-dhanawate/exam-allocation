package handler

import (
	"exam-allocation/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *service.AllocationService
}

func NewHandler(service *service.AllocationService) *Handler {
	return &Handler{service: service}
}

// POST /allocate
func (h *Handler) RunAllocation(c *gin.Context) {
	result, err := h.service.RunAllocation(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// GET /allocation/:registration_number
func (h *Handler) GetAllocation(c *gin.Context) {
	regNo := c.Param("registration_number")
	if regNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "registration_number is required",
		})
		return
	}

	result, err := h.service.GetAllocation(regNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}