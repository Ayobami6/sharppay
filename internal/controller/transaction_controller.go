package controller

import (
	"net/http"
	"strconv"

	"sharppay/internal/repository"
	"sharppay/internal/service"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	txService service.TransactionService
	userRepo  repository.UserRepository
}

func NewTransactionController(txService service.TransactionService, userRepo repository.UserRepository) *TransactionController {
	return &TransactionController{txService: txService, userRepo: userRepo}
}

func (ctrl *TransactionController) GetHistory(c *gin.Context) {
	userID := c.MustGet("user_id").(int)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	txType := c.Query("type")
	status := c.Query("status")

	history, err := ctrl.txService.GetHistory(c.Request.Context(), userID, limit, offset, txType, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get transaction history"})
		return
	}
	c.JSON(http.StatusOK, history)
}

func (ctrl *TransactionController) GetTransaction(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	txID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction ID"})
		return
	}

	tx, err := ctrl.txService.GetTransaction(c.Request.Context(), userID, txID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
		return
	}
	c.JSON(http.StatusOK, tx)
}

func (ctrl *TransactionController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/history", ctrl.GetHistory)
	r.GET("/:id", ctrl.GetTransaction)
}
