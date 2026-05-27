package models

import "time"

type ScoreRule struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Weight      float64   `json:"weight" db:"weight"`
	Category    string    `json:"category" db:"category"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

const (
	RuleCategoryTimeWindow      = "time_window"
	RuleCategoryUpdateFrequency = "update_frequency"
	RuleCategoryDelayHistory    = "delay_history"
	RuleCategoryStage           = "stage"
	RuleCategoryCustomerTier    = "customer_tier"
)
