package models

import "time"

type RoadmapItem struct {
	ID          int       `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Stage       string    `json:"stage" db:"stage"`
	TargetDate  time.Time `json:"target_date" db:"target_date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

const (
	StageDiscovery    = "discovery"
	StagePlanning     = "planning"
	StageDevelopment  = "development"
	StageTesting      = "testing"
	StageDeployment   = "deployment"
	StageCompleted    = "completed"
)

func GetStageUncertainty(stage string) float64 {
	switch stage {
	case StageDiscovery:
		return 1.0
	case StagePlanning:
		return 0.85
	case StageDevelopment:
		return 0.65
	case StageTesting:
		return 0.45
	case StageDeployment:
		return 0.25
	case StageCompleted:
		return 0.1
	default:
		return 0.5
	}
}
