package db

import (
	"database/sql"

	"sharppay/pkg/logger"
	"go.uber.org/zap"
)

func CreateSchema(db *sql.DB) {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			tag TEXT UNIQUE NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS wallets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER UNIQUE NOT NULL,
			balance DECIMAL(18, 2) NOT NULL DEFAULT 0.00,
			account_number TEXT UNIQUE NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sender_wallet_id INTEGER,
			receiver_wallet_id INTEGER,
			amount DECIMAL(18, 2) NOT NULL,
			type TEXT NOT NULL,
			status TEXT NOT NULL,
			reference TEXT UNIQUE NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (sender_wallet_id) REFERENCES wallets(id),
			FOREIGN KEY (receiver_wallet_id) REFERENCES wallets(id)
		);`,
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			logger.Log.Fatal("Failed to create schema", zap.Error(err), zap.String("query", query))
		}
	}
	logger.Log.Info("Database schema initialized successfully")
}
