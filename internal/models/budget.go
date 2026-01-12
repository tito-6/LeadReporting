package models

import "time"

// Budget represents a project budget for a specific date range and platform
type Budget struct {
	ID        string    `json:"id"`
	Project   string    `json:"project"`
	Platform  string    `json:"platform"`
	Amount    float64   `json:"amount"`
	StartDate string    `json:"start_date"` // YYYY-MM-DD
	EndDate   string    `json:"end_date"`   // YYYY-MM-DD
	CreatedAt time.Time `json:"created_at"`
}

// BudgetStats holds budget vs actual expense comparison
type BudgetStats struct {
	Project       string  `json:"project"`
	Platform      string  `json:"platform"`
	Budget        float64 `json:"budget"`
	Actual        float64 `json:"actual"`
	Difference    float64 `json:"difference"`    // Budget - Actual
	UtilizationPct float64 `json:"utilization_pct"` // (Actual / Budget) * 100
	StartDate     string  `json:"start_date"`
	EndDate       string  `json:"end_date"`
}
