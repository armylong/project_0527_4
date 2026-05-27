package models

import "time"

type DelayEvent struct {
	ID           int       `json:"id" db:"id"`
	CommitmentID int       `json:"commitment_id" db:"commitment_id"`
	Reason       string    `json:"reason" db:"reason"`
	Days         int       `json:"days" db:"days"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

const (
	DelayReasonResourceConstraint = "resource_constraint"
	DelayReasonTechnicalIssue     = "technical_issue"
	DelayReasonCustomerRequest    = "customer_request"
	DelayReasonDependency         = "dependency"
	DelayReasonOther              = "other"
)
