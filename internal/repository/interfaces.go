package repository

import (
	"context"
	"database/sql"

	"sharppay/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByTag(ctx context.Context, tag string) (*model.User, error)
}

type WalletRepository interface {
	Create(ctx context.Context, wallet *model.Wallet) error
	GetByUserID(ctx context.Context, userID int) (*model.Wallet, error)
	GetByAccountNumber(ctx context.Context, accNo string) (*model.Wallet, error)
	UpdateBalance(ctx context.Context, walletID int, amount float64) error
	GetTx(ctx context.Context) (*sql.Tx, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *model.Transaction) error
	CreateWithTx(ctx context.Context, sqlTx *sql.Tx, tx *model.Transaction) error
	GetByWalletID(ctx context.Context, walletID int, limit, offset int, txType, status string) ([]model.Transaction, error)
	GetByID(ctx context.Context, id int) (*model.Transaction, error)
}
