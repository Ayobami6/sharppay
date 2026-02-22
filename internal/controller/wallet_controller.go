package controller

import (
	"net/http"

	"sharppay/internal/service"

	"github.com/gin-gonic/gin"
)

type WalletController struct {
	walletService service.WalletService
}

func NewWalletController(walletService service.WalletService) *WalletController {
	return &WalletController{walletService: walletService}
}

func (ctrl *WalletController) GetDetails(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	wallet, err := ctrl.walletService.GetWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get wallet details"})
		return
	}
	c.JSON(http.StatusOK, wallet)
}

type fundRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

func (ctrl *WalletController) Fund(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	var req fundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.walletService.FundWallet(c.Request.Context(), userID, req.Amount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fund wallet"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "wallet funded successfully"})
}

func (ctrl *WalletController) FailFund(c *gin.Context) {
	userID := c.MustGet("user_id").(int)
	var req fundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.walletService.FailFundWallet(c.Request.Context(), userID, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "funding simulation completed (failed)"})
}

func (ctrl *WalletController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/details", ctrl.GetDetails)
	r.POST("/fund", ctrl.Fund)
	r.POST("/fund/fail", ctrl.FailFund)
}
