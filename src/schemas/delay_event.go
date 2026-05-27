package schemas

import "time"

type DelayEventCreateRequest struct {
	CommitmentID int    `json:"commitment_id" validate:"required"`
	Reason       string `json:"reason" validate:"required,oneof=resource_constraint technical_issue customer_request dependency other"`
	Days         int    `json:"days" validate:"required,min=1"`
}

type DelayEventResponse struct {
	ID           int       `json:"id"`
	CommitmentID int       `json:"commitment_id"`
	Reason       string    `json:"reason"`
	Days         int       `json:"days"`
	CreatedAt    time.Time `json:"created_at"`
}

type DelayEventListResponse struct {
	Events []DelayEventResponse `json:"events"`
	Total  int                  `json:"total"`
}
