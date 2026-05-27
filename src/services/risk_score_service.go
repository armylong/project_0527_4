package services

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
)

type RiskScoreService struct {
	riskScoreRepo     *repositories.RiskScoreRepository
	commitmentRepo    *repositories.CommitmentRepository
	customerRepo      *repositories.CustomerRepository
	roadmapItemRepo   *repositories.RoadmapItemRepository
	ownerUpdateRepo   *repositories.OwnerUpdateRepository
	delayEventRepo    *repositories.DelayEventRepository
	scoreRuleRepo     *repositories.ScoreRuleRepository
}

func NewRiskScoreService(
	riskScoreRepo *repositories.RiskScoreRepository,
	commitmentRepo *repositories.CommitmentRepository,
	customerRepo *repositories.CustomerRepository,
	roadmapItemRepo *repositories.RoadmapItemRepository,
	ownerUpdateRepo *repositories.OwnerUpdateRepository,
	delayEventRepo *repositories.DelayEventRepository,
	scoreRuleRepo *repositories.ScoreRuleRepository,
) *RiskScoreService {
	return &RiskScoreService{
		riskScoreRepo:   riskScoreRepo,
		commitmentRepo:  commitmentRepo,
		customerRepo:    customerRepo,
		roadmapItemRepo: roadmapItemRepo,
		ownerUpdateRepo: ownerUpdateRepo,
		delayEventRepo:  delayEventRepo,
		scoreRuleRepo:   scoreRuleRepo,
	}
}

func (s *RiskScoreService) CalculateRisk(commitmentID int) (*models.RiskScore, error) {
	commitment, err := s.commitmentRepo.GetByID(commitmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get commitment: %w", err)
	}
	if commitment == nil {
		return nil, fmt.Errorf("commitment not found")
	}

	customer, err := s.customerRepo.GetByID(commitment.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer: %w", err)
	}

	roadmapItem, err := s.roadmapItemRepo.GetByID(commitment.ItemID)
	if err != nil {
		return nil, fmt.Errorf("failed to get roadmap item: %w", err)
	}

	updateCount, _ := s.ownerUpdateRepo.CountByCommitmentID(commitmentID)
	delayEvents, _ := s.delayEventRepo.GetByCommitmentID(commitmentID)
	delayCount := len(delayEvents)
	totalDelayDays := 0
	for _, event := range delayEvents {
		totalDelayDays += event.Days
	}

	var reasons []string
	var totalScore float64 = 0

	tierWeight := models.GetTierWeight(customer.Tier)
	tierScore := (1.0 - tierWeight) * 20
	totalScore += tierScore
	reasons = append(reasons, fmt.Sprintf("客户等级权重: %.2f (分数: %.2f)", tierWeight, tierScore))

	now := time.Now()
	daysUntilWindow := int(commitment.WindowEnd.Sub(now).Hours() / 24)
	var windowScore float64
	if daysUntilWindow < 0 {
		windowScore = 30
		reasons = append(reasons, fmt.Sprintf("承诺窗口已过期 %d 天 (分数: %.2f)", -daysUntilWindow, windowScore))
	} else if daysUntilWindow <= 7 {
		windowScore = 25
		reasons = append(reasons, fmt.Sprintf("承诺窗口剩余 %d 天 (分数: %.2f)", daysUntilWindow, windowScore))
	} else if daysUntilWindow <= 14 {
		windowScore = 15
		reasons = append(reasons, fmt.Sprintf("承诺窗口剩余 %d 天 (分数: %.2f)", daysUntilWindow, windowScore))
	} else if daysUntilWindow <= 30 {
		windowScore = 8
		reasons = append(reasons, fmt.Sprintf("承诺窗口剩余 %d 天 (分数: %.2f)", daysUntilWindow, windowScore))
	} else {
		windowScore = 0
		reasons = append(reasons, fmt.Sprintf("承诺窗口剩余 %d 天 (分数: %.2f)", daysUntilWindow, windowScore))
	}
	totalScore += windowScore

	var updateScore float64
	if updateCount == 0 {
		updateScore = 20
		reasons = append(reasons, "无更新记录 (分数: 20.00)")
	} else if updateCount == 1 {
		updateScore = 12
		reasons = append(reasons, fmt.Sprintf("更新记录数: %d (分数: %.2f)", updateCount, updateScore))
	} else if updateCount <= 3 {
		updateScore = 6
		reasons = append(reasons, fmt.Sprintf("更新记录数: %d (分数: %.2f)", updateCount, updateScore))
	} else {
		updateScore = 0
		reasons = append(reasons, fmt.Sprintf("更新记录数: %d (分数: %.2f)", updateCount, updateScore))
	}
	totalScore += updateScore

	delayScore := float64(delayCount*5) + float64(totalDelayDays)*0.5
	if delayScore > 20 {
		delayScore = 20
	}
	if delayCount > 0 {
		reasons = append(reasons, fmt.Sprintf("顺延次数: %d, 累计天数: %d (分数: %.2f)", delayCount, totalDelayDays, delayScore))
	} else {
		reasons = append(reasons, "无顺延记录 (分数: 0.00)")
	}
	totalScore += delayScore

	stageUncertainty := models.GetStageUncertainty(roadmapItem.Stage)
	stageScore := stageUncertainty * 10
	totalScore += stageScore
	reasons = append(reasons, fmt.Sprintf("路线图阶段不确定性: %.2f (分数: %.2f)", stageUncertainty, stageScore))

	if totalScore > 100 {
		totalScore = 100
	}

	riskScore := &models.RiskScore{
		CommitmentID: commitmentID,
		Score:        totalScore,
		Level:        models.GetRiskLevel(totalScore),
		Reasons:      strings.Join(reasons, "; "),
	}

	if err := s.riskScoreRepo.Upsert(riskScore); err != nil {
		return nil, fmt.Errorf("failed to save risk score: %w", err)
	}

	return riskScore, nil
}

func (s *RiskScoreService) CalculateAllRisks() (int, int, error) {
	commitments, err := s.commitmentRepo.GetAll(1000, 0)
	if err != nil {
		return 0, 0, err
	}

	calculated := 0
	failed := 0

	for _, commitment := range commitments {
		_, err := s.CalculateRisk(commitment.ID)
		if err != nil {
			failed++
		} else {
			calculated++
		}
	}

	return calculated, failed, nil
}

func (s *RiskScoreService) GetByCommitmentID(commitmentID int) (*models.RiskScore, error) {
	return s.riskScoreRepo.GetByCommitmentID(commitmentID)
}

func (s *RiskScoreService) GetAll(limit, offset int) ([]models.RiskScore, int, error) {
	scores, err := s.riskScoreRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return scores, len(scores), nil
}

func (s *RiskScoreService) GetLeaderboard(limit int) (*schemas.RiskLeaderboardResponse, error) {
	scores, err := s.riskScoreRepo.GetLeaderboard(limit)
	if err != nil {
		return nil, err
	}

	var items []schemas.RiskLeaderboardItem
	for _, score := range scores {
		commitment, err := s.commitmentRepo.GetByID(score.CommitmentID)
		if err != nil || commitment == nil {
			continue
		}

		customer, err := s.customerRepo.GetByID(commitment.CustomerID)
		if err != nil || customer == nil {
			continue
		}

		items = append(items, schemas.RiskLeaderboardItem{
			CommitmentID:    score.CommitmentID,
			CommitmentTitle: commitment.Title,
			CustomerName:    customer.Name,
			CustomerTier:    customer.Tier,
			Score:           score.Score,
			Level:           score.Level,
			WindowEnd:       commitment.WindowEnd.Format("2006-01-02"),
		})
	}

	return &schemas.RiskLeaderboardResponse{
		Items: items,
		Total: len(items),
	}, nil
}

func (s *RiskScoreService) Delete(id int) error {
	return s.riskScoreRepo.Delete(id)
}

func (s *RiskScoreService) GetByID(id int) (*models.RiskScore, error) {
	score, err := s.riskScoreRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if score == nil {
		return nil, sql.ErrNoRows
	}
	return score, nil
}
