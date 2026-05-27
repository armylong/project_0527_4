package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type ScoreRuleRepository struct {
	db *sql.DB
}

func NewScoreRuleRepository(db *sql.DB) *ScoreRuleRepository {
	return &ScoreRuleRepository{db: db}
}

func (r *ScoreRuleRepository) Create(rule *models.ScoreRule) error {
	query := `
		INSERT INTO score_rules (name, description, weight, category, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(query, rule.Name, rule.Description, rule.Weight, rule.Category, rule.IsActive).
		Scan(&rule.ID, &rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create score rule: %w", err)
	}
	return nil
}

func (r *ScoreRuleRepository) GetByID(id int) (*models.ScoreRule, error) {
	query := `
		SELECT id, name, description, weight, category, is_active, created_at, updated_at
		FROM score_rules
		WHERE id = $1
	`
	rule := &models.ScoreRule{}
	err := r.db.QueryRow(query, id).
		Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Weight,
			&rule.Category, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get score rule: %w", err)
	}
	return rule, nil
}

func (r *ScoreRuleRepository) GetByName(name string) (*models.ScoreRule, error) {
	query := `
		SELECT id, name, description, weight, category, is_active, created_at, updated_at
		FROM score_rules
		WHERE name = $1
	`
	rule := &models.ScoreRule{}
	err := r.db.QueryRow(query, name).
		Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Weight,
			&rule.Category, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get score rule: %w", err)
	}
	return rule, nil
}

func (r *ScoreRuleRepository) GetAll(limit, offset int) ([]models.ScoreRule, error) {
	query := `
		SELECT id, name, description, weight, category, is_active, created_at, updated_at
		FROM score_rules
		ORDER BY category, name
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get score rules: %w", err)
	}
	defer rows.Close()

	var rules []models.ScoreRule
	for rows.Next() {
		var rule models.ScoreRule
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Weight,
			&rule.Category, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan score rule: %w", err)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *ScoreRuleRepository) GetActive() ([]models.ScoreRule, error) {
	query := `
		SELECT id, name, description, weight, category, is_active, created_at, updated_at
		FROM score_rules
		WHERE is_active = TRUE
		ORDER BY category, name
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get active score rules: %w", err)
	}
	defer rows.Close()

	var rules []models.ScoreRule
	for rows.Next() {
		var rule models.ScoreRule
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Weight,
			&rule.Category, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan score rule: %w", err)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *ScoreRuleRepository) GetByCategory(category string) ([]models.ScoreRule, error) {
	query := `
		SELECT id, name, description, weight, category, is_active, created_at, updated_at
		FROM score_rules
		WHERE category = $1 AND is_active = TRUE
		ORDER BY name
	`
	rows, err := r.db.Query(query, category)
	if err != nil {
		return nil, fmt.Errorf("failed to get score rules by category: %w", err)
	}
	defer rows.Close()

	var rules []models.ScoreRule
	for rows.Next() {
		var rule models.ScoreRule
		if err := rows.Scan(&rule.ID, &rule.Name, &rule.Description, &rule.Weight,
			&rule.Category, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan score rule: %w", err)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (r *ScoreRuleRepository) Update(rule *models.ScoreRule) error {
	query := `
		UPDATE score_rules
		SET name = $1, description = $2, weight = $3, category = $4, is_active = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING updated_at
	`
	err := r.db.QueryRow(query, rule.Name, rule.Description, rule.Weight,
		rule.Category, rule.IsActive, rule.ID).Scan(&rule.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update score rule: %w", err)
	}
	return nil
}

func (r *ScoreRuleRepository) Delete(id int) error {
	query := `DELETE FROM score_rules WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete score rule: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
