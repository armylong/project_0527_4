package schemas

import "time"

type OwnerUpdateCreateRequest struct {
	CommitmentID int    `json:"commitment_id" validate:"required"`
	Content      string `json:"content" validate:"required"`
	Author       string `json:"author" validate:"required"`
}

type OwnerUpdateResponse struct {
	ID           int       `json:"id"`
	CommitmentID int       `json:"commitment_id"`
	Content      string    `json:"content"`
	Author       string    `json:"author"`
	CreatedAt    time.Time `json:"created_at"`
}

type OwnerUpdateListResponse struct {
	Updates []OwnerUpdateResponse `json:"updates"`
	Total   int                   `json:"total"`
}
