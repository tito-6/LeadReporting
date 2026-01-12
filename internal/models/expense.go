package models

import "time"

// Expense represents a marketing expense in TL assigned to month, platform, and project
type Expense struct {
	ID        string    `json:"id"`
	AmountTL  float64   `json:"amount_tl"`
	Month     string    `json:"month"`      // format: YYYY-MM (for backward compatibility)
	StartDate string    `json:"start_date"` // format: YYYY-MM-DD
	EndDate   string    `json:"end_date"`   // format: YYYY-MM-DD
	Platform  string    `json:"platform"`   // e.g., Meta, Google
	Project   string    `json:"project"`    // e.g., Model Sanayi, Model Kuyum
	Notes     string    `json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ExpenseSummary groups totals for simple dashboard summaries
type ExpenseSummary struct {
	Total            float64            `json:"total"`
	ByMonth          map[string]float64 `json:"by_month"`
	ByPlatform       map[string]float64 `json:"by_platform"`
	ByProject        map[string]float64 `json:"by_project"`
	SelectedMonth    string             `json:"selected_month,omitempty"`
	SelectedProject  string             `json:"selected_project,omitempty"`
	SelectedPlatform string             `json:"selected_platform,omitempty"`
}
