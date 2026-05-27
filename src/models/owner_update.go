package models

import "time"

type OwnerUpdate struct {
	ID           int       `json:"id" db:"id"`
	CommitmentID int       `json:"commitment_id" db:"commitment_id"`
	Content      string    `json:"content" db:"content"`
	Author       string    `json:"author" db:"author"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
