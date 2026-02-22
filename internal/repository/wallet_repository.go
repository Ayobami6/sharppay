package repository

import (
	"context"
	"database/sql"

	"sharppay/internal/model"
)

type walletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) Create(ctx context.Context, wallet *model.Wallet) error {
	query := `INSERT INTO wallets (user_id, balance, account_number) VALUES (?, ?, ?) RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query, wallet.UserID, wallet.Balance, wallet.AccountNumber).Scan(&wallet.ID, &wallet.CreatedAt, &wallet.UpdatedAt)
}

func (r *walletRepository) GetByUserID(ctx context.Context, userID int) (*model.Wallet, error) {
	var wallet model.Wallet
	query := `SELECT id, user_id, balance, account_number, created_at, updated_at FROM wallets WHERE user_id = ?`
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.AccountNumber, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) GetByAccountNumber(ctx context.Context, accNo string) (*model.Wallet, error) {
	var wallet model.Wallet
	query := `SELECT id, user_id, balance, account_number, created_at, updated_at FROM wallets WHERE account_number = ?`
	err := r.db.QueryRowContext(ctx, query, accNo).Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.AccountNumber, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) UpdateBalance(ctx context.Context, walletID int, amount float64) error {
	query := `UPDATE wallets SET balance = balance + ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, amount, walletID)
	return err
}

func (r *walletRepository) GetTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}
