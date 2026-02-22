package repository

import (
	"context"
	"database/sql"

	"sharppay/internal/model"
)

type transactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, tx *model.Transaction) error {
	query := `INSERT INTO transactions (sender_wallet_id, receiver_wallet_id, amount, type, status, reference) 
			  VALUES (?, ?, ?, ?, ?, ?) RETURNING id, created_at`
	return r.db.QueryRowContext(ctx, query, tx.SenderWalletID, tx.ReceiverWalletID, tx.Amount, tx.Type, tx.Status, tx.Reference).Scan(&tx.ID, &tx.CreatedAt)
}

func (r *transactionRepository) CreateWithTx(ctx context.Context, sqlTx *sql.Tx, tx *model.Transaction) error {
	query := `INSERT INTO transactions (sender_wallet_id, receiver_wallet_id, amount, type, status, reference) 
			  VALUES (?, ?, ?, ?, ?, ?) RETURNING id, created_at`
	return sqlTx.QueryRowContext(ctx, query, tx.SenderWalletID, tx.ReceiverWalletID, tx.Amount, tx.Type, tx.Status, tx.Reference).Scan(&tx.ID, &tx.CreatedAt)
}

func (r *transactionRepository) GetByWalletID(ctx context.Context, walletID int, limit, offset int, txType, status string) ([]model.Transaction, error) {
	query := `SELECT id, sender_wallet_id, receiver_wallet_id, amount, type, status, reference, created_at 
			  FROM transactions WHERE (sender_wallet_id = ? OR receiver_wallet_id = ?)`

	args := []interface{}{walletID, walletID}

	if txType != "" {
		query += " AND type = ?"
		args = append(args, txType)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	if offset > 0 {
		query += " OFFSET ?"
		args = append(args, offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []model.Transaction
	for rows.Next() {
		var tx model.Transaction
		err := rows.Scan(&tx.ID, &tx.SenderWalletID, &tx.ReceiverWalletID, &tx.Amount, &tx.Type, &tx.Status, &tx.Reference, &tx.CreatedAt)
		if err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, nil
}

func (r *transactionRepository) GetByID(ctx context.Context, id int) (*model.Transaction, error) {
	query := `SELECT id, sender_wallet_id, receiver_wallet_id, amount, type, status, reference, created_at 
			  FROM transactions WHERE id = ?`
	var tx model.Transaction
	err := r.db.QueryRowContext(ctx, query, id).Scan(&tx.ID, &tx.SenderWalletID, &tx.ReceiverWalletID, &tx.Amount, &tx.Type, &tx.Status, &tx.Reference, &tx.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &tx, nil
}
