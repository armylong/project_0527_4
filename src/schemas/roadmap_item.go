package schemas

import "time"

type RoadmapItemCreateRequest struct {
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description,omitempty"`
	Stage       string    `json:"stage" validate:"required,oneof=discovery planning development testing deployment completed"`
	TargetDate  time.Time `json:"target_date" validate:"required"`
}

type RoadmapItemUpdateRequest struct {
	Title       string    `json:"title,omitempty" validate:"omitempty"`
	Description string    `json:"description,omitempty"`
	Stage       string    `json:"stage,omitempty" validate:"omitempty,oneof=discovery planning development testing deployment completed"`
	TargetDate  time.Time `json:"target_date,omitempty" validate:"omitempty"`
}

type RoadmapItemResponse struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Stage       string    `json:"stage"`
	TargetDate  time.Time `json:"target_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RoadmapItemListResponse struct {
	Items []RoadmapItemResponse `json:"items"`
	Total int                   `json:"total"`
}
