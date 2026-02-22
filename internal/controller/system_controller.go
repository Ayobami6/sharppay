package controller

import (
	"net/http"
	"sharppay/internal/service"

	"github.com/gin-gonic/gin"
)

type SystemController struct {
	systemService service.SystemService
}

func NewSystemController(systemService service.SystemService) *SystemController {
	return &SystemController{systemService: systemService}
}

func (ctrl *SystemController) GetLatestLog(c *gin.Context) {
	log, err := ctrl.systemService.GetLatestLog(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get system log"})
		return
	}
	c.JSON(http.StatusOK, log)
}

func (ctrl *SystemController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/log", ctrl.GetLatestLog)
}
