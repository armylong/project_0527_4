package repositories

import (
	"database/sql"
	"fmt"

	"commitment-risk-api/src/models"
)

type RoadmapItemRepository struct {
	db *sql.DB
}

func NewRoadmapItemRepository(db *sql.DB) *RoadmapItemRepository {
	return &RoadmapItemRepository{db: db}
}

func (r *RoadmapItemRepository) Create(item *models.RoadmapItem) error {
	query := `
		INSERT INTO roadmap_items (title, description, stage, target_date)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(query, item.Title, item.Description, item.Stage, item.TargetDate).
		Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create roadmap item: %w", err)
	}
	return nil
}

func (r *RoadmapItemRepository) GetByID(id int) (*models.RoadmapItem, error) {
	query := `
		SELECT id, title, description, stage, target_date, created_at, updated_at
		FROM roadmap_items
		WHERE id = $1
	`
	item := &models.RoadmapItem{}
	err := r.db.QueryRow(query, id).
		Scan(&item.ID, &item.Title, &item.Description, &item.Stage,
			&item.TargetDate, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get roadmap item: %w", err)
	}
	return item, nil
}

func (r *RoadmapItemRepository) GetAll(limit, offset int) ([]models.RoadmapItem, error) {
	query := `
		SELECT id, title, description, stage, target_date, created_at, updated_at
		FROM roadmap_items
		ORDER BY target_date ASC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get roadmap items: %w", err)
	}
	defer rows.Close()

	var items []models.RoadmapItem
	for rows.Next() {
		var item models.RoadmapItem
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Stage,
			&item.TargetDate, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan roadmap item: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *RoadmapItemRepository) Update(item *models.RoadmapItem) error {
	query := `
		UPDATE roadmap_items
		SET title = $1, description = $2, stage = $3, target_date = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING updated_at
	`
	err := r.db.QueryRow(query, item.Title, item.Description, item.Stage, item.TargetDate, item.ID).
		Scan(&item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update roadmap item: %w", err)
	}
	return nil
}

func (r *RoadmapItemRepository) Delete(id int) error {
	query := `DELETE FROM roadmap_items WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete roadmap item: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *RoadmapItemRepository) Count() (int, error) {
	query := `SELECT COUNT(*) FROM roadmap_items`
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count roadmap items: %w", err)
	}
	return count, nil
}
