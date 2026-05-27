package schemas

import "time"

type CustomerCreateRequest struct {
	Name          string  `json:"name" validate:"required"`
	Tier          string  `json:"tier" validate:"required,oneof=enterprise premium standard basic"`
	ContractValue float64 `json:"contract_value" validate:"required,min=0"`
}

type CustomerUpdateRequest struct {
	Name          string  `json:"name,omitempty" validate:"omitempty"`
	Tier          string  `json:"tier,omitempty" validate:"omitempty,oneof=enterprise premium standard basic"`
	ContractValue float64 `json:"contract_value,omitempty" validate:"omitempty,min=0"`
}

type CustomerResponse struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	Tier          string    `json:"tier"`
	ContractValue float64   `json:"contract_value"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CustomerListResponse struct {
	Customers []CustomerResponse `json:"customers"`
	Total     int                `json:"total"`
}
