package model

import (
	"time"
)

type Token struct {
	ID              int       `json:"id" db:"id"`
	ContractAddress string    `json:"contract_address" db:"contract_address"`
	Symbol          string    `json:"symbol" db:"symbol"`
	Name            string    `json:"name" db:"name"`
	Decimals        int       `json:"decimals" db:"decimals"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type CreateTokenRequest struct {
	ContractAddress string `json:"contract_address" binding:"required"`
	Symbol          string `json:"symbol" binding:"required"`
	Name            string `json:"name" binding:"required"`
	Decimals        int    `json:"decimals" binding:"required"`
}

type UpdateTokenRequest struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Decimals int    `json:"decimals"`
	IsActive *bool  `json:"is_active"`
}