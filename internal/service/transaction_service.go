package service

import (
	"context"
	"fmt"

	"sharppay/internal/model"
	"sharppay/internal/repository"
)

type TransactionService interface {
	GetHistory(ctx context.Context, userID int, limit, offset int, txType, status string) ([]model.Transaction, error)
	GetTransaction(ctx context.Context, userID int, txID int) (*model.Transaction, error)
}

type transactionService struct {
	walletRepo repository.WalletRepository
	txRepo     repository.TransactionRepository
}

func NewTransactionService(walletRepo repository.WalletRepository, txRepo repository.TransactionRepository) TransactionService {
	return &transactionService{walletRepo: walletRepo, txRepo: txRepo}
}

func (s *transactionService) GetHistory(ctx context.Context, userID int, limit, offset int, txType, status string) ([]model.Transaction, error) {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.txRepo.GetByWalletID(ctx, wallet.ID, limit, offset, txType, status)
}

func (s *transactionService) GetTransaction(ctx context.Context, userID int, txID int) (*model.Transaction, error) {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	tx, err := s.txRepo.GetByID(ctx, txID)
	if err != nil {
		return nil, err
	}

	// Verify ownership: user must be sender or receiver
	if (tx.SenderWalletID != nil && *tx.SenderWalletID == wallet.ID) || (tx.ReceiverWalletID != nil && *tx.ReceiverWalletID == wallet.ID) {
		return tx, nil
	}

	return nil, fmt.Errorf("transaction not found or access denied")
}
