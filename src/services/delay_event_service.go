package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type DelayEventService struct {
	repo           *repositories.DelayEventRepository
	commitmentRepo *repositories.CommitmentRepository
}

func NewDelayEventService(repo *repositories.DelayEventRepository, commitmentRepo *repositories.CommitmentRepository) *DelayEventService {
	return &DelayEventService{repo: repo, commitmentRepo: commitmentRepo}
}

func (s *DelayEventService) Create(req *schemas.DelayEventCreateRequest) (*models.DelayEvent, error) {
	commitment, err := s.commitmentRepo.GetByID(req.CommitmentID)
	if err != nil {
		return nil, err
	}
	if commitment == nil {
		return nil, errors.New("commitment not found")
	}

	event := &models.DelayEvent{
		CommitmentID: req.CommitmentID,
		Reason:       req.Reason,
		Days:         req.Days,
	}
	if err := s.repo.Create(event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *DelayEventService) GetByID(id int) (*models.DelayEvent, error) {
	event, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, errors.New("delay event not found")
	}
	return event, nil
}

func (s *DelayEventService) GetByCommitmentID(commitmentID int) ([]models.DelayEvent, error) {
	return s.repo.GetByCommitmentID(commitmentID)
}

func (s *DelayEventService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
