package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"sharppay/internal/model"
	"sharppay/internal/repository"
)

type TransferService interface {
	TransferToTag(ctx context.Context, senderUserID int, receiverTag string, amount float64) error
	TransferToBank(ctx context.Context, senderUserID int, bankDetails string, amount float64) error
	FailTransferToTag(ctx context.Context, senderUserID int, receiverTag string, amount float64) error
	FailTransferToBank(ctx context.Context, senderUserID int, bankDetails string, amount float64) error
	SimulateTransferError(ctx context.Context) error
}

type transferService struct {
	userRepo   repository.UserRepository
	walletRepo repository.WalletRepository
	txRepo     repository.TransactionRepository
}

func NewTransferService(userRepo repository.UserRepository, walletRepo repository.WalletRepository, txRepo repository.TransactionRepository) TransferService {
	return &transferService{userRepo: userRepo, walletRepo: walletRepo, txRepo: txRepo}
}

func (s *transferService) TransferToTag(ctx context.Context, senderUserID int, receiverTag string, amount float64) error {
	senderWallet, err := s.walletRepo.GetByUserID(ctx, senderUserID)
	if err != nil {
		return err
	}

	if senderWallet.Balance < amount {
		return errors.New("insufficient funds")
	}

	receiver, err := s.userRepo.GetByTag(ctx, receiverTag)
	if err != nil {
		return errors.New("receiver not found")
	}

	receiverWallet, err := s.walletRepo.GetByUserID(ctx, receiver.ID)
	if err != nil {
		return err
	}

	dbTx, err := s.walletRepo.GetTx(ctx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback()

	// Debit sender
	if err := s.walletRepo.UpdateBalance(ctx, senderWallet.ID, -amount); err != nil {
		return err
	}

	// Credit receiver
	if err := s.walletRepo.UpdateBalance(ctx, receiverWallet.ID, amount); err != nil {
		return err
	}

	// Transaction record
	tx := &model.Transaction{
		SenderWalletID:   &senderWallet.ID,
		ReceiverWalletID: &receiverWallet.ID,
		Amount:           amount,
		Type:             "transfer",
		Status:           "completed",
		Reference:        fmt.Sprintf("TRF-%d-%d-%d", time.Now().Unix(), senderWallet.ID, receiverWallet.ID),
	}

	if err := s.txRepo.CreateWithTx(ctx, dbTx, tx); err != nil {
		return err
	}

	return dbTx.Commit()
}

func (s *transferService) TransferToBank(ctx context.Context, senderUserID int, bankDetails string, amount float64) error {
	senderWallet, err := s.walletRepo.GetByUserID(ctx, senderUserID)
	if err != nil {
		return err
	}

	if senderWallet.Balance < amount {
		return errors.New("insufficient funds")
	}

	dbTx, err := s.walletRepo.GetTx(ctx)
	if err != nil {
		return err
	}
	defer dbTx.Rollback()

	// Debit sender
	if err := s.walletRepo.UpdateBalance(ctx, senderWallet.ID, -amount); err != nil {
		return err
	}

	// Transaction record
	tx := &model.Transaction{
		SenderWalletID: &senderWallet.ID,
		Amount:         amount,
		Type:           "withdrawal",
		Status:         "completed",
		Reference:      fmt.Sprintf("WTH-%d-%d", time.Now().Unix(), senderWallet.ID),
	}

	if err := s.txRepo.CreateWithTx(ctx, dbTx, tx); err != nil {
		return err
	}

	return dbTx.Commit()
}

func (s *transferService) FailTransferToTag(ctx context.Context, senderUserID int, receiverTag string, amount float64) error {
	senderWallet, err := s.walletRepo.GetByUserID(ctx, senderUserID)
	if err != nil {
		return err
	}

	receiver, err := s.userRepo.GetByTag(ctx, receiverTag)
	if err != nil {
		return errors.New("receiver not found")
	}

	receiverWallet, err := s.walletRepo.GetByUserID(ctx, receiver.ID)
	if err != nil {
		return err
	}

	// Transaction record with FAILED status
	tx := &model.Transaction{
		SenderWalletID:   &senderWallet.ID,
		ReceiverWalletID: &receiverWallet.ID,
		Amount:           amount,
		Type:             "transfer",
		Status:           "failed",
		Reference:        fmt.Sprintf("FAIL-TRF-%d-%d-%d", time.Now().Unix(), senderWallet.ID, receiverWallet.ID),
	}

	if err := s.txRepo.Create(ctx, tx); err != nil {
		return err
	}

	return errors.New("simulated transfer failure")
}

func (s *transferService) FailTransferToBank(ctx context.Context, senderUserID int, bankDetails string, amount float64) error {
	senderWallet, err := s.walletRepo.GetByUserID(ctx, senderUserID)
	if err != nil {
		return err
	}

	// Transaction record with FAILED status
	tx := &model.Transaction{
		SenderWalletID: &senderWallet.ID,
		Amount:         amount,
		Type:           "withdrawal",
		Status:         "failed",
		Reference:      fmt.Sprintf("FAIL-WTH-%d-%d", time.Now().Unix(), senderWallet.ID),
	}

	if err := s.txRepo.Create(ctx, tx); err != nil {
		return err
	}

	return errors.New("simulated bank transfer failure")
}

func (s *transferService) SimulateTransferError(ctx context.Context) error {
	return errors.New("simulated fatal error in transfer processing")
}
