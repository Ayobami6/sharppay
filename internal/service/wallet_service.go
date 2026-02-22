package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"sharppay/internal/model"
	"sharppay/internal/repository"
)

type WalletService interface {
	CreateWallet(ctx context.Context, userID int) (*model.Wallet, error)
	GetWallet(ctx context.Context, userID int) (*model.Wallet, error)
	FundWallet(ctx context.Context, userID int, amount float64) error
	FailFundWallet(ctx context.Context, userID int, amount float64) error
}

type walletService struct {
	walletRepo repository.WalletRepository
	txRepo     repository.TransactionRepository
}

func NewWalletService(walletRepo repository.WalletRepository, txRepo repository.TransactionRepository) WalletService {
	return &walletService{walletRepo: walletRepo, txRepo: txRepo}
}

func (s *walletService) CreateWallet(ctx context.Context, userID int) (*model.Wallet, error) {
	accNo := s.generateAccountNumber()
	wallet := &model.Wallet{
		UserID:        userID,
		Balance:       0,
		AccountNumber: accNo,
	}

	if err := s.walletRepo.Create(ctx, wallet); err != nil {
		return nil, err
	}
	return wallet, nil
}

func (s *walletService) GetWallet(ctx context.Context, userID int) (*model.Wallet, error) {
	return s.walletRepo.GetByUserID(ctx, userID)
}

func (s *walletService) FundWallet(ctx context.Context, userID int, amount float64) error {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	dbTx, err := s.walletRepo.GetTx(ctx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback()

	// Update balance
	if err := s.walletRepo.UpdateBalance(ctx, wallet.ID, amount); err != nil {
		return err
	}

	// Create transaction record
	tx := &model.Transaction{
		ReceiverWalletID: &wallet.ID,
		Amount:           amount,
		Type:             "funding",
		Status:           "completed",
		Reference:        fmt.Sprintf("FUND-%d-%d", time.Now().Unix(), wallet.ID),
	}

	if err := s.txRepo.CreateWithTx(ctx, dbTx, tx); err != nil {
		return err
	}

	return dbTx.Commit()
}

func (s *walletService) FailFundWallet(ctx context.Context, userID int, amount float64) error {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	// Create a FAILED transaction record
	tx := &model.Transaction{
		ReceiverWalletID: &wallet.ID,
		Amount:           amount,
		Type:             "funding",
		Status:           "failed",
		Reference:        fmt.Sprintf("FAIL-FUND-%d-%d", time.Now().Unix(), wallet.ID),
	}

	if err := s.txRepo.Create(ctx, tx); err != nil {
		return err
	}

	return fmt.Errorf("simulated funding failure")
}

func (s *walletService) generateAccountNumber() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("01%08d", rand.Intn(100000000))
}
