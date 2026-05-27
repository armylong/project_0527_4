package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type ScoreRuleService struct {
	repo *repositories.ScoreRuleRepository
}

func NewScoreRuleService(repo *repositories.ScoreRuleRepository) *ScoreRuleService {
	return &ScoreRuleService{repo: repo}
}

func (s *ScoreRuleService) Create(req *schemas.ScoreRuleCreateRequest) (*models.ScoreRule, error) {
	existing, err := s.repo.GetByName(req.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("rule with this name already exists")
	}

	rule := &models.ScoreRule{
		Name:        req.Name,
		Description: req.Description,
		Weight:      req.Weight,
		Category:    req.Category,
		IsActive:    req.IsActive,
	}
	if err := s.repo.Create(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *ScoreRuleService) GetByID(id int) (*models.ScoreRule, error) {
	rule, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, errors.New("score rule not found")
	}
	return rule, nil
}

func (s *ScoreRuleService) GetAll(limit, offset int) ([]models.ScoreRule, int, error) {
	rules, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return rules, len(rules), nil
}

func (s *ScoreRuleService) GetActive() ([]models.ScoreRule, error) {
	return s.repo.GetActive()
}

func (s *ScoreRuleService) GetByCategory(category string) ([]models.ScoreRule, error) {
	return s.repo.GetByCategory(category)
}

func (s *ScoreRuleService) Update(id int, req *schemas.ScoreRuleUpdateRequest) (*models.ScoreRule, error) {
	rule, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, errors.New("score rule not found")
	}

	if req.Name != "" {
		rule.Name = req.Name
	}
	if req.Description != "" {
		rule.Description = req.Description
	}
	if req.Weight != 0 {
		rule.Weight = req.Weight
	}
	if req.Category != "" {
		rule.Category = req.Category
	}
	if req.IsActive != nil {
		rule.IsActive = *req.IsActive
	}

	if err := s.repo.Update(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *ScoreRuleService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
