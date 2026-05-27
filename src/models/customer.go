package models

import "time"

type Customer struct {
	ID            int       `json:"id" db:"id"`
	Name          string    `json:"name" db:"name"`
	Tier          string    `json:"tier" db:"tier"`
	ContractValue float64   `json:"contract_value" db:"contract_value"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

const (
	CustomerTierEnterprise = "enterprise"
	CustomerTierPremium    = "premium"
	CustomerTierStandard   = "standard"
	CustomerTierBasic      = "basic"
)

func GetTierWeight(tier string) float64 {
	switch tier {
	case CustomerTierEnterprise:
		return 1.0
	case CustomerTierPremium:
		return 0.8
	case CustomerTierStandard:
		return 0.6
	case CustomerTierBasic:
		return 0.4
	default:
		return 0.5
	}
}
