package controller

import (
	"net/http"

	"sharppay/internal/service"
	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	txService service.TransactionService
}

func NewTransactionController(txService service.TransactionService) *TransactionController {
	return &TransactionController{txService: txService}
}

func (ctrl *TransactionController) GetHistory(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	history, err := ctrl.txService.GetHistory(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get transaction history"})
		return
	}
	c.JSON(http.StatusOK, history)
}

func (ctrl *TransactionController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/history", ctrl.GetHistory)
}
