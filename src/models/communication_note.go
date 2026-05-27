package models

import "time"

type CommunicationNote struct {
	ID         int       `json:"id" db:"id"`
	CustomerID int       `json:"customer_id" db:"customer_id"`
	Summary    string    `json:"summary" db:"summary"`
	Author     string    `json:"author" db:"author"`
	Type       string    `json:"type" db:"type"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

const (
	NoteTypeMeeting    = "meeting"
	NoteTypeEmail      = "email"
	NoteTypeCall       = "call"
	NoteTypeOther      = "other"
)
