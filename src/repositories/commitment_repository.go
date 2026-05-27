package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type CommitmentRepository struct {
	db *sql.DB
}

func NewCommitmentRepository(db *sql.DB) *CommitmentRepository {
	return &CommitmentRepository{db: db}
}

func (r *CommitmentRepository) Create(commitment *models.Commitment) error {
	query := `
		INSERT INTO commitments (customer_id, item_id, title, description, window_end, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(query, commitment.CustomerID, commitment.ItemID, commitment.Title,
		commitment.Description, commitment.WindowEnd, commitment.Status).
		Scan(&commitment.ID, &commitment.CreatedAt, &commitment.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create commitment: %w", err)
	}
	return nil
}

func (r *CommitmentRepository) GetByID(id int) (*models.Commitment, error) {
	query := `
		SELECT id, customer_id, item_id, title, description, window_end, status, created_at, updated_at
		FROM commitments
		WHERE id = $1
	`
	commitment := &models.Commitment{}
	err := r.db.QueryRow(query, id).
		Scan(&commitment.ID, &commitment.CustomerID, &commitment.ItemID, &commitment.Title,
			&commitment.Description, &commitment.WindowEnd, &commitment.Status,
			&commitment.CreatedAt, &commitment.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get commitment: %w", err)
	}
	return commitment, nil
}

func (r *CommitmentRepository) GetAll(limit, offset int) ([]models.Commitment, error) {
	query := `
		SELECT id, customer_id, item_id, title, description, window_end, status, created_at, updated_at
		FROM commitments
		ORDER BY window_end ASC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get commitments: %w", err)
	}
	defer rows.Close()

	var commitments []models.Commitment
	for rows.Next() {
		var commitment models.Commitment
		if err := rows.Scan(&commitment.ID, &commitment.CustomerID, &commitment.ItemID,
			&commitment.Title, &commitment.Description, &commitment.WindowEnd,
			&commitment.Status, &commitment.CreatedAt, &commitment.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan commitment: %w", err)
		}
		commitments = append(commitments, commitment)
	}
	return commitments, nil
}

func (r *CommitmentRepository) GetByCustomerID(customerID int) ([]models.Commitment, error) {
	query := `
		SELECT id, customer_id, item_id, title, description, window_end, status, created_at, updated_at
		FROM commitments
		WHERE customer_id = $1
		ORDER BY window_end ASC
	`
	rows, err := r.db.Query(query, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get commitments by customer: %w", err)
	}
	defer rows.Close()

	var commitments []models.Commitment
	for rows.Next() {
		var commitment models.Commitment
		if err := rows.Scan(&commitment.ID, &commitment.CustomerID, &commitment.ItemID,
			&commitment.Title, &commitment.Description, &commitment.WindowEnd,
			&commitment.Status, &commitment.CreatedAt, &commitment.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan commitment: %w", err)
		}
		commitments = append(commitments, commitment)
	}
	return commitments, nil
}

func (r *CommitmentRepository) Update(commitment *models.Commitment) error {
	query := `
		UPDATE commitments
		SET title = $1, description = $2, window_end = $3, status = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING updated_at
	`
	err := r.db.QueryRow(query, commitment.Title, commitment.Description, commitment.WindowEnd,
		commitment.Status, commitment.ID).Scan(&commitment.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update commitment: %w", err)
	}
	return nil
}

func (r *CommitmentRepository) Delete(id int) error {
	query := `DELETE FROM commitments WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete commitment: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *CommitmentRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM commitments`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count commitments: %w", err)
	}
	return count, nil
}
