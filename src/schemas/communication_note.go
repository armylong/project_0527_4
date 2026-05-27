package schemas

import "time"

type CommunicationNoteCreateRequest struct {
	CustomerID int    `json:"customer_id" validate:"required"`
	Summary    string `json:"summary" validate:"required"`
	Author     string `json:"author" validate:"required"`
	Type       string `json:"type" validate:"required,oneof=meeting email call other"`
}

type CommunicationNoteResponse struct {
	ID         int       `json:"id"`
	CustomerID int       `json:"customer_id"`
	Summary    string    `json:"summary"`
	Author     string    `json:"author"`
	Type       string    `json:"type"`
	CreatedAt  time.Time `json:"created_at"`
}

type CommunicationNoteListResponse struct {
	Notes []CommunicationNoteResponse `json:"notes"`
	Total int                         `json:"total"`
}
