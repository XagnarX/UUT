package model

import (
	"math/big"
	"time"
)

type Transaction struct {
	ID              int64     `json:"id" db:"id"`
	TxHash          string    `json:"tx_hash" db:"tx_hash"`
	BlockNumber     int64     `json:"block_number" db:"block_number"`
	BlockHash       string    `json:"block_hash" db:"block_hash"`
	LogIndex        int       `json:"log_index" db:"log_index"`
	Timestamp       time.Time `json:"timestamp" db:"timestamp"`
	FromAddress     string    `json:"from_address" db:"from_address"`
	ToAddress       string    `json:"to_address" db:"to_address"`
	TokenAddress    string    `json:"token_address" db:"token_address"`
	Amount          string    `json:"amount" db:"amount"`
	GasUsed         *int64    `json:"gas_used,omitempty" db:"gas_used"`
	GasPrice        *int64    `json:"gas_price,omitempty" db:"gas_price"`
	TransactionFee  *string   `json:"transaction_fee,omitempty" db:"transaction_fee"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type TransactionFilter struct {
	FromAddress  string    `json:"from_address,omitempty"`
	ToAddress    string    `json:"to_address,omitempty"`
	TokenAddress string    `json:"token_address,omitempty"`
	StartTime    *time.Time `json:"start_time,omitempty"`
	EndTime      *time.Time `json:"end_time,omitempty"`
	MinAmount    *string   `json:"min_amount,omitempty"`
	MaxAmount    *string   `json:"max_amount,omitempty"`
	Limit        int       `json:"limit,omitempty"`
	Offset       int       `json:"offset,omitempty"`
}

type TransactionListResponse struct {
	Transactions []Transaction `json:"transactions"`
	Total        int64         `json:"total"`
	Page         int           `json:"page"`
	PerPage      int           `json:"per_page"`
}

type RawTransaction struct {
	Hash        string
	BlockNumber *big.Int
	BlockHash   string
	LogIndex    int
	Timestamp   time.Time
	From        string
	To          string
	Token       string
	Amount      *big.Int
	GasUsed     *big.Int
	GasPrice    *big.Int
}