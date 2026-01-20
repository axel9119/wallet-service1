package handler

import (
	"net/http"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WalletHandler struct {
	svc *service.WalletService
}

func NewWalletHandler(svc *service.WalletService) *WalletHandler {
	return &WalletHandler{svc: svc}
}

type WalletRequest struct {
	WalletID      uuid.UUID `json:"walletId"`
	OperationType string    `json:"operationType"`
	Amount        int64     `json:"amount"`
}

func (h *WalletHandler) Register(r *gin.Engine) {
	r.POST("/api/v1/wallet", h.HandleWallet)
	r.GET("/api/v1/wallets/:id", h.GetBalance)
}

func (h *WalletHandler) HandleWallet(c *gin.Context) {
	var req WalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var err error
	switch req.OperationType {
	case "DEPOSIT":
		err = h.svc.Deposit(req.WalletID, req.Amount)
	case "WITHDRAW":
		err = h.svc.Withdraw(req.WalletID, req.Amount)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid operation type"})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *WalletHandler) GetBalance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID"})
		return
	}

	balance, err := h.svc.GetBalance(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"walletId": id, "balance": balance})
}

