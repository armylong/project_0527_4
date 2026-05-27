package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type OwnerUpdateRepository struct {
	db *sql.DB
}

func NewOwnerUpdateRepository(db *sql.DB) *OwnerUpdateRepository {
	return &OwnerUpdateRepository{db: db}
}

func (r *OwnerUpdateRepository) Create(update *models.OwnerUpdate) error {
	query := `
		INSERT INTO owner_updates (commitment_id, content, author)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(query, update.CommitmentID, update.Content, update.Author).
		Scan(&update.ID, &update.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create owner update: %w", err)
	}
	return nil
}

func (r *OwnerUpdateRepository) GetByID(id int) (*models.OwnerUpdate, error) {
	query := `
		SELECT id, commitment_id, content, author, created_at
		FROM owner_updates
		WHERE id = $1
	`
	update := &models.OwnerUpdate{}
	err := r.db.QueryRow(query, id).
		Scan(&update.ID, &update.CommitmentID, &update.Content, &update.Author, &update.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get owner update: %w", err)
	}
	return update, nil
}

func (r *OwnerUpdateRepository) GetByCommitmentID(commitmentID int) ([]models.OwnerUpdate, error) {
	query := `
		SELECT id, commitment_id, content, author, created_at
		FROM owner_updates
		WHERE commitment_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, commitmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner updates: %w", err)
	}
	defer rows.Close()

	var updates []models.OwnerUpdate
	for rows.Next() {
		var update models.OwnerUpdate
		if err := rows.Scan(&update.ID, &update.CommitmentID, &update.Content,
			&update.Author, &update.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan owner update: %w", err)
		}
		updates = append(updates, update)
	}
	return updates, nil
}

func (r *OwnerUpdateRepository) CountByCommitmentID(commitmentID int) (int, error) {
	query := `SELECT COUNT(*) FROM owner_updates WHERE commitment_id = $1`
	var count int
	err := r.db.QueryRow(query, commitmentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count owner updates: %w", err)
	}
	return count, nil
}

func (r *OwnerUpdateRepository) Delete(id int) error {
	query := `DELETE FROM owner_updates WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete owner update: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
