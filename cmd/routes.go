package main

import (
	"exam-allocation/internal/handler"

	"github.com/gin-gonic/gin"
)

func setupRoutes(r *gin.Engine, h *handler.Handler) {
	// Allocation routes
	api := r.Group("/api/v1")
	{
		api.POST("/allocate", h.RunAllocation)
		api.GET("/allocation/:registration_number", h.GetAllocation)
	}
}
