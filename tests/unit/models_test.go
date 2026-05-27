package unit

import (
	"testing"

	"commitment-risk-api/src/models"
)

func TestGetTierWeight(t *testing.T) {
	tests := []struct {
		tier     string
		expected float64
	}{
		{models.CustomerTierEnterprise, 1.0},
		{models.CustomerTierPremium, 0.8},
		{models.CustomerTierStandard, 0.6},
		{models.CustomerTierBasic, 0.4},
		{"unknown", 0.5},
	}

	for _, test := range tests {
		result := models.GetTierWeight(test.tier)
		if result != test.expected {
			t.Errorf("GetTierWeight(%s) = %f, expected %f", test.tier, result, test.expected)
		}
	}
}

func TestGetStageUncertainty(t *testing.T) {
	tests := []struct {
		stage    string
		expected float64
	}{
		{models.StageDiscovery, 1.0},
		{models.StagePlanning, 0.85},
		{models.StageDevelopment, 0.65},
		{models.StageTesting, 0.45},
		{models.StageDeployment, 0.25},
		{models.StageCompleted, 0.1},
		{"unknown", 0.5},
	}

	for _, test := range tests {
		result := models.GetStageUncertainty(test.stage)
		if result != test.expected {
			t.Errorf("GetStageUncertainty(%s) = %f, expected %f", test.stage, result, test.expected)
		}
	}
}

func TestGetRiskLevel(t *testing.T) {
	tests := []struct {
		score    float64
		expected string
	}{
		{85, models.RiskLevelCritical},
		{75, models.RiskLevelHigh},
		{55, models.RiskLevelMedium},
		{25, models.RiskLevelLow},
		{80, models.RiskLevelCritical},
		{60, models.RiskLevelHigh},
		{40, models.RiskLevelMedium},
	}

	for _, test := range tests {
		result := models.GetRiskLevel(test.score)
		if result != test.expected {
			t.Errorf("GetRiskLevel(%f) = %s, expected %s", test.score, result, test.expected)
		}
	}
}
