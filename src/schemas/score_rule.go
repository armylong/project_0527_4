package schemas

import "time"

type ScoreRuleCreateRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description string  `json:"description,omitempty"`
	Weight      float64 `json:"weight" validate:"required,min=0,max=1"`
	Category    string  `json:"category" validate:"required,oneof=time_window update_frequency delay_history stage customer_tier"`
	IsActive    bool    `json:"is_active"`
}

type ScoreRuleUpdateRequest struct {
	Name        string  `json:"name,omitempty" validate:"omitempty"`
	Description string  `json:"description,omitempty"`
	Weight      float64 `json:"weight,omitempty" validate:"omitempty,min=0,max=1"`
	Category    string  `json:"category,omitempty" validate:"omitempty,oneof=time_window update_frequency delay_history stage customer_tier"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

type ScoreRuleResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Weight      float64   `json:"weight"`
	Category    string    `json:"category"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ScoreRuleListResponse struct {
	Rules []ScoreRuleResponse `json:"rules"`
	Total int                 `json:"total"`
}
