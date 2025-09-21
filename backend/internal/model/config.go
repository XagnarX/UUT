package model

import (
	"time"
)

type Config struct {
	ID          int       `json:"id" db:"id"`
	Key         string    `json:"key" db:"key"`
	Value       string    `json:"value" db:"value"`
	DataType    string    `json:"data_type" db:"data_type"`
	Description *string   `json:"description,omitempty" db:"description"`
	IsEditable  bool      `json:"is_editable" db:"is_editable"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type UpdateConfigRequest struct {
	Value string `json:"value" binding:"required"`
}

type SystemStatus struct {
	IsMonitoring       bool      `json:"is_monitoring"`
	LastBlockProcessed int64     `json:"last_block_processed"`
	LastUpdateTime     time.Time `json:"last_update_time"`
	ConnectionStatus   string    `json:"connection_status"`
	ErrorCount         int64     `json:"error_count"`
	ProcessedTxCount   int64     `json:"processed_tx_count"`
	MonitoredTokens    []string  `json:"monitored_tokens"`
}

type MonitoringStats struct {
	TransactionsPerMinute float64 `json:"transactions_per_minute"`
	AverageProcessingTime float64 `json:"average_processing_time"`
	MemoryUsage          float64 `json:"memory_usage"`
	CPUUsage             float64 `json:"cpu_usage"`
}