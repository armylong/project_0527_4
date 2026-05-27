package models

import "time"

type Commitment struct {
	ID          int       `json:"id" db:"id"`
	CustomerID  int       `json:"customer_id" db:"customer_id"`
	ItemID      int       `json:"item_id" db:"item_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	WindowEnd   time.Time `json:"window_end" db:"window_end"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

const (
	CommitmentStatusPending    = "pending"
	CommitmentStatusInProgress = "in_progress"
	CommitmentStatusCompleted  = "completed"
	CommitmentStatusOverdue    = "overdue"
)
