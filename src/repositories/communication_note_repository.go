package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type CommunicationNoteRepository struct {
	db *sql.DB
}

func NewCommunicationNoteRepository(db *sql.DB) *CommunicationNoteRepository {
	return &CommunicationNoteRepository{db: db}
}

func (r *CommunicationNoteRepository) Create(note *models.CommunicationNote) error {
	query := `
		INSERT INTO communication_notes (customer_id, summary, author, type)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(query, note.CustomerID, note.Summary, note.Author, note.Type).
		Scan(&note.ID, &note.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create communication note: %w", err)
	}
	return nil
}

func (r *CommunicationNoteRepository) GetByID(id int) (*models.CommunicationNote, error) {
	query := `
		SELECT id, customer_id, summary, author, type, created_at
		FROM communication_notes
		WHERE id = $1
	`
	note := &models.CommunicationNote{}
	err := r.db.QueryRow(query, id).
		Scan(&note.ID, &note.CustomerID, &note.Summary, &note.Author, &note.Type, &note.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get communication note: %w", err)
	}
	return note, nil
}

func (r *CommunicationNoteRepository) GetByCustomerID(customerID int) ([]models.CommunicationNote, error) {
	query := `
		SELECT id, customer_id, summary, author, type, created_at
		FROM communication_notes
		WHERE customer_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get communication notes: %w", err)
	}
	defer rows.Close()

	var notes []models.CommunicationNote
	for rows.Next() {
		var note models.CommunicationNote
		if err := rows.Scan(&note.ID, &note.CustomerID, &note.Summary,
			&note.Author, &note.Type, &note.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan communication note: %w", err)
		}
		notes = append(notes, note)
	}
	return notes, nil
}

func (r *CommunicationNoteRepository) GetAll(limit, offset int) ([]models.CommunicationNote, error) {
	query := `
		SELECT id, customer_id, summary, author, type, created_at
		FROM communication_notes
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get communication notes: %w", err)
	}
	defer rows.Close()

	var notes []models.CommunicationNote
	for rows.Next() {
		var note models.CommunicationNote
		if err := rows.Scan(&note.ID, &note.CustomerID, &note.Summary,
			&note.Author, &note.Type, &note.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan communication note: %w", err)
		}
		notes = append(notes, note)
	}
	return notes, nil
}

func (r *CommunicationNoteRepository) Delete(id int) error {
	query := `DELETE FROM communication_notes WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete communication note: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
