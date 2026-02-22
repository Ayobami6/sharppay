package controller

import (
	"net/http"

	"sharppay/internal/service"
	"sharppay/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TransferController struct {
	transferService service.TransferService
}

func NewTransferController(transferService service.TransferService) *TransferController {
	return &TransferController{transferService: transferService}
}

type transferTagRequest struct {
	Tag    string  `json:"tag" binding:"required"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

func (ctrl *TransferController) TransferToTag(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	var req transferTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.transferService.TransferToTag(c.Request.Context(), userID, req.Tag, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "transfer successful"})
}

type transferBankRequest struct {
	BankDetails string  `json:"bank_details" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
}

func (ctrl *TransferController) TransferToBank(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	var req transferBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.transferService.TransferToBank(c.Request.Context(), userID, req.BankDetails, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "bank transfer simulation successful"})
}

func (ctrl *TransferController) FailTransferToTag(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	var req transferTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.transferService.FailTransferToTag(c.Request.Context(), userID, req.Tag, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "transfer simulation completed (failed)"})
}

func (ctrl *TransferController) FailTransferToBank(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	var req transferBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.transferService.FailTransferToBank(c.Request.Context(), userID, req.BankDetails, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "bank transfer simulation completed (failed)"})
}

func (ctrl *TransferController) SimulateError(c *gin.Context) {
	err := ctrl.transferService.SimulateTransferError(c.Request.Context())
	logger.Log.Error("transfer internal server error", zap.Error(err))
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}

func (ctrl *TransferController) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/tag", ctrl.TransferToTag)
	r.POST("/bank", ctrl.TransferToBank)
	r.POST("/tag/fail", ctrl.FailTransferToTag)
	r.POST("/bank/fail", ctrl.FailTransferToBank)
	r.GET("/simulate-error", ctrl.SimulateError)
}
