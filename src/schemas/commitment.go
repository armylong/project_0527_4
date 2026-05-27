package schemas

import "time"

type CommitmentCreateRequest struct {
	CustomerID  int       `json:"customer_id" validate:"required"`
	ItemID      int       `json:"item_id" validate:"required"`
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description,omitempty"`
	WindowEnd   time.Time `json:"window_end" validate:"required"`
	Status      string    `json:"status,omitempty" validate:"omitempty,oneof=pending in_progress completed overdue"`
}

type CommitmentUpdateRequest struct {
	Title       string    `json:"title,omitempty" validate:"omitempty"`
	Description string    `json:"description,omitempty"`
	WindowEnd   time.Time `json:"window_end,omitempty" validate:"omitempty"`
	Status      string    `json:"status,omitempty" validate:"omitempty,oneof=pending in_progress completed overdue"`
}

type CommitmentResponse struct {
	ID          int       `json:"id"`
	CustomerID  int       `json:"customer_id"`
	ItemID      int       `json:"item_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	WindowEnd   time.Time `json:"window_end"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CommitmentListResponse struct {
	Commitments []CommitmentResponse `json:"commitments"`
	Total       int                  `json:"total"`
}

type CommitmentDetailResponse struct {
	Commitment  CommitmentResponse `json:"commitment"`
	RiskScore   *RiskScoreResponse `json:"risk_score,omitempty"`
	UpdateCount int                `json:"update_count"`
	DelayCount  int                `json:"delay_count"`
}
