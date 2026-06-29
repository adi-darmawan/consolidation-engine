package controllers

import (
	"net/http"

	"github.com/adi-darmawan/consolidation-engine/services"
	"github.com/gin-gonic/gin"
)

type ConsolidationController struct {
	service *services.ConsolidationService
}

func NewConsolidationController(service *services.ConsolidationService) *ConsolidationController {
	return &ConsolidationController{service: service}
}

func (ctrl *ConsolidationController) TriggerConsolidation(c *gin.Context) {
	// Panggil service tanpa window duration lagi
	instructions, err := ctrl.service.ProcessConsolidation()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "success",
		"message":      "Consolidation engine selesai memproses seluruh antrean.",
		"total_groups": len(instructions),
		"instructions": instructions,
	})
}