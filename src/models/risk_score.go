package models

import "time"

type RiskScore struct {
	ID           int       `json:"id" db:"id"`
	CommitmentID int       `json:"commitment_id" db:"commitment_id"`
	Score        float64   `json:"score" db:"score"`
	Level        string    `json:"level" db:"level"`
	Reasons      string    `json:"reasons" db:"reasons"`
	CalculatedAt time.Time `json:"calculated_at" db:"calculated_at"`
}

const (
	RiskLevelLow      = "low"
	RiskLevelMedium   = "medium"
	RiskLevelHigh     = "high"
	RiskLevelCritical = "critical"
)

func GetRiskLevel(score float64) string {
	if score >= 80 {
		return RiskLevelCritical
	} else if score >= 60 {
		return RiskLevelHigh
	} else if score >= 40 {
		return RiskLevelMedium
	}
	return RiskLevelLow
}
