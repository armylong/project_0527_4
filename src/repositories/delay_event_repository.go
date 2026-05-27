package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type DelayEventRepository struct {
	db *sql.DB
}

func NewDelayEventRepository(db *sql.DB) *DelayEventRepository {
	return &DelayEventRepository{db: db}
}

func (r *DelayEventRepository) Create(event *models.DelayEvent) error {
	query := `
		INSERT INTO delay_events (commitment_id, reason, days)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(query, event.CommitmentID, event.Reason, event.Days).
		Scan(&event.ID, &event.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create delay event: %w", err)
	}
	return nil
}

func (r *DelayEventRepository) GetByID(id int) (*models.DelayEvent, error) {
	query := `
		SELECT id, commitment_id, reason, days, created_at
		FROM delay_events
		WHERE id = $1
	`
	event := &models.DelayEvent{}
	err := r.db.QueryRow(query, id).
		Scan(&event.ID, &event.CommitmentID, &event.Reason, &event.Days, &event.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get delay event: %w", err)
	}
	return event, nil
}

func (r *DelayEventRepository) GetByCommitmentID(commitmentID int) ([]models.DelayEvent, error) {
	query := `
		SELECT id, commitment_id, reason, days, created_at
		FROM delay_events
		WHERE commitment_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, commitmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get delay events: %w", err)
	}
	defer rows.Close()

	var events []models.DelayEvent
	for rows.Next() {
		var event models.DelayEvent
		if err := rows.Scan(&event.ID, &event.CommitmentID, &event.Reason,
			&event.Days, &event.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan delay event: %w", err)
		}
		events = append(events, event)
	}
	return events, nil
}

func (r *DelayEventRepository) CountByCommitmentID(commitmentID int) (int, error) {
	query := `SELECT COUNT(*) FROM delay_events WHERE commitment_id = $1`
	var count int
	err := r.db.QueryRow(query, commitmentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count delay events: %w", err)
	}
	return count, nil
}

func (r *DelayEventRepository) GetTotalDaysByCommitmentID(commitmentID int) (int, error) {
	query := `SELECT COALESCE(SUM(days), 0) FROM delay_events WHERE commitment_id = $1`
	var total int
	err := r.db.QueryRow(query, commitmentID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to get total delay days: %w", err)
	}
	return total, nil
}

func (r *DelayEventRepository) Delete(id int) error {
	query := `DELETE FROM delay_events WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete delay event: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
