package model

import (
	"time"
)

type SuspiciousActivity struct {
	ID                  int64     `json:"id" db:"id"`
	Address             string    `json:"address" db:"address"`
	TokenAddress        string    `json:"token_address" db:"token_address"`
	Amount              string    `json:"amount" db:"amount"`
	TransactionCount    int       `json:"transaction_count" db:"transaction_count"`
	TimeWindowStart     time.Time `json:"time_window_start" db:"time_window_start"`
	TimeWindowEnd       time.Time `json:"time_window_end" db:"time_window_end"`
	TimeWindowDuration  string    `json:"time_window_duration" db:"time_window_duration"`
	Severity            int       `json:"severity" db:"severity"`
	Status              string    `json:"status" db:"status"`
	Description         *string   `json:"description,omitempty" db:"description"`
	RelatedTxHashes     []string  `json:"related_tx_hashes" db:"related_tx_hashes"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}

type SuspiciousActivityFilter struct {
	Address      string     `json:"address,omitempty"`
	TokenAddress string     `json:"token_address,omitempty"`
	Status       string     `json:"status,omitempty"`
	MinSeverity  *int       `json:"min_severity,omitempty"`
	MaxSeverity  *int       `json:"max_severity,omitempty"`
	StartTime    *time.Time `json:"start_time,omitempty"`
	EndTime      *time.Time `json:"end_time,omitempty"`
	Limit        int        `json:"limit,omitempty"`
	Offset       int        `json:"offset,omitempty"`
}

type UpdateSuspiciousActivityRequest struct {
	Status      *string `json:"status,omitempty"`
	Description *string `json:"description,omitempty"`
}

type SuspiciousActivityListResponse struct {
	Activities []SuspiciousActivity `json:"activities"`
	Total      int64                `json:"total"`
	Page       int                  `json:"page"`
	PerPage    int                  `json:"per_page"`
}

type AnalyticsResponse struct {
	TotalTransactions        int64                    `json:"total_transactions"`
	SuspiciousActivities     int64                    `json:"suspicious_activities"`
	TopSuspiciousAddresses   []SuspiciousAddressStat  `json:"top_suspicious_addresses"`
	TokenStats               []TokenStat              `json:"token_stats"`
	TimeSeriesData           []TimeSeriesData         `json:"time_series_data"`
	SeverityDistribution     []SeverityDistribution   `json:"severity_distribution"`
}

type SuspiciousAddressStat struct {
	Address     string `json:"address"`
	Count       int64  `json:"count"`
	TotalAmount string `json:"total_amount"`
}

type TokenStat struct {
	TokenAddress    string `json:"token_address"`
	Symbol          string `json:"symbol"`
	TransactionCount int64 `json:"transaction_count"`
	SuspiciousCount  int64 `json:"suspicious_count"`
}

type TimeSeriesData struct {
	Time                time.Time `json:"time"`
	TransactionCount    int64     `json:"transaction_count"`
	SuspiciousCount     int64     `json:"suspicious_count"`
}

type SeverityDistribution struct {
	Severity int   `json:"severity"`
	Count    int64 `json:"count"`
}