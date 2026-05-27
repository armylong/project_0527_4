package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type RiskScoreRepository struct {
	db *sql.DB
}

func NewRiskScoreRepository(db *sql.DB) *RiskScoreRepository {
	return &RiskScoreRepository{db: db}
}

func (r *RiskScoreRepository) Create(score *models.RiskScore) error {
	query := `
		INSERT INTO risk_scores (commitment_id, score, level, reasons)
		VALUES ($1, $2, $3, $4)
		RETURNING id, calculated_at
	`
	err := r.db.QueryRow(query, score.CommitmentID, score.Score, score.Level, score.Reasons).
		Scan(&score.ID, &score.CalculatedAt)
	if err != nil {
		return fmt.Errorf("failed to create risk score: %w", err)
	}
	return nil
}

func (r *RiskScoreRepository) Upsert(score *models.RiskScore) error {
	query := `
		INSERT INTO risk_scores (commitment_id, score, level, reasons)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (commitment_id)
		DO UPDATE SET score = $2, level = $3, reasons = $4, calculated_at = CURRENT_TIMESTAMP
		RETURNING id, calculated_at
	`
	err := r.db.QueryRow(query, score.CommitmentID, score.Score, score.Level, score.Reasons).
		Scan(&score.ID, &score.CalculatedAt)
	if err != nil {
		return fmt.Errorf("failed to upsert risk score: %w", err)
	}
	return nil
}

func (r *RiskScoreRepository) GetByID(id int) (*models.RiskScore, error) {
	query := `
		SELECT id, commitment_id, score, level, reasons, calculated_at
		FROM risk_scores
		WHERE id = $1
	`
	score := &models.RiskScore{}
	err := r.db.QueryRow(query, id).
		Scan(&score.ID, &score.CommitmentID, &score.Score, &score.Level,
			&score.Reasons, &score.CalculatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get risk score: %w", err)
	}
	return score, nil
}

func (r *RiskScoreRepository) GetByCommitmentID(commitmentID int) (*models.RiskScore, error) {
	query := `
		SELECT id, commitment_id, score, level, reasons, calculated_at
		FROM risk_scores
		WHERE commitment_id = $1
	`
	score := &models.RiskScore{}
	err := r.db.QueryRow(query, commitmentID).
		Scan(&score.ID, &score.CommitmentID, &score.Score, &score.Level,
			&score.Reasons, &score.CalculatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get risk score: %w", err)
	}
	return score, nil
}

func (r *RiskScoreRepository) GetAll(limit, offset int) ([]models.RiskScore, error) {
	query := `
		SELECT id, commitment_id, score, level, reasons, calculated_at
		FROM risk_scores
		ORDER BY score DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get risk scores: %w", err)
	}
	defer rows.Close()

	var scores []models.RiskScore
	for rows.Next() {
		var score models.RiskScore
		if err := rows.Scan(&score.ID, &score.CommitmentID, &score.Score,
			&score.Level, &score.Reasons, &score.CalculatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan risk score: %w", err)
		}
		scores = append(scores, score)
	}
	return scores, nil
}

func (r *RiskScoreRepository) GetLeaderboard(limit int) ([]models.RiskScore, error) {
	query := `
		SELECT id, commitment_id, score, level, reasons, calculated_at
		FROM risk_scores
		WHERE level IN ('high', 'critical')
		ORDER BY score DESC
		LIMIT $1
	`
	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get leaderboard: %w", err)
	}
	defer rows.Close()

	var scores []models.RiskScore
	for rows.Next() {
		var score models.RiskScore
		if err := rows.Scan(&score.ID, &score.CommitmentID, &score.Score,
			&score.Level, &score.Reasons, &score.CalculatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan risk score: %w", err)
		}
		scores = append(scores, score)
	}
	return scores, nil
}

func (r *RiskScoreRepository) Delete(id int) error {
	query := `DELETE FROM risk_scores WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete risk score: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *RiskScoreRepository) DeleteByCommitmentID(commitmentID int) error {
	query := `DELETE FROM risk_scores WHERE commitment_id = $1`
	_, err := r.db.Exec(query, commitmentID)
	if err != nil {
		return fmt.Errorf("failed to delete risk score by commitment: %w", err)
	}
	return nil
}
