package model

import "time"

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Tag       string    `json:"tag"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Wallet struct {
	ID            int       `json:"id"`
	UserID        int       `json:"user_id"`
	Balance       float64   `json:"balance"`
	AccountNumber string    `json:"account_number"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Transaction struct {
	ID               int       `json:"id"`
	SenderWalletID   *int      `json:"sender_wallet_id"`
	ReceiverWalletID *int      `json:"receiver_wallet_id"`
	Amount           float64   `json:"amount"`
	Type             string    `json:"type"`   // "funding", "transfer", "withdrawal"
	Status           string    `json:"status"` // "pending", "completed", "failed"
	Reference        string    `json:"reference"`
	CreatedAt        time.Time `json:"created_at"`
}

type SystemLog struct {
	Level     string      `json:"level"`
	Timestamp string      `json:"timestamp"`
	Caller    string      `json:"caller"`
	Message   string      `json:"message"`
	Source    string      `json:"source"`
	Metadata  LogMetadata `json:"metadata"`
}

type LogMetadata struct {
	DurationMS  float64 `json:"duration_ms"`
	Environment string  `json:"environment"`
	RequestID   string  `json:"request_id"`
	StatusCode  int     `json:"status_code"`
}
