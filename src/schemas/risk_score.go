package schemas

import "time"

type RiskScoreResponse struct {
	ID           int       `json:"id"`
	CommitmentID int       `json:"commitment_id"`
	Score        float64   `json:"score"`
	Level        string    `json:"level"`
	Reasons      string    `json:"reasons"`
	CalculatedAt time.Time `json:"calculated_at"`
}

type RiskScoreListResponse struct {
	Scores []RiskScoreResponse `json:"scores"`
	Total  int                 `json:"total"`
}

type RiskLeaderboardItem struct {
	CommitmentID    int     `json:"commitment_id"`
	CommitmentTitle string  `json:"commitment_title"`
	CustomerName    string  `json:"customer_name"`
	CustomerTier    string  `json:"customer_tier"`
	Score           float64 `json:"score"`
	Level           string  `json:"level"`
	WindowEnd       string  `json:"window_end"`
}

type RiskLeaderboardResponse struct {
	Items []RiskLeaderboardItem `json:"items"`
	Total int                   `json:"total"`
}

type CalculateRiskRequest struct {
	CommitmentID int `json:"commitment_id" validate:"required"`
}

type CalculateAllRiskResponse struct {
	Calculated int `json:"calculated"`
	Failed     int `json:"failed"`
}
