package db

import (
	"database/sql"
	"os"

	"sharppay/pkg/logger"
	_ "github.com/mattn/go-sqlite3"
	"go.uber.org/zap"
)

func InitDB() *sql.DB {
	dbPath := os.Getenv("DATABASE_URL")
	if dbPath == "" {
		dbPath = "./sharppay.db"
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}

	if err = db.Ping(); err != nil {
		logger.Log.Fatal("Failed to ping database", zap.Error(err))
	}

	logger.Log.Info("Successfully connected to SQLite database")
	return db
}
