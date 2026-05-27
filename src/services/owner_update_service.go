package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type OwnerUpdateService struct {
	repo           *repositories.OwnerUpdateRepository
	commitmentRepo *repositories.CommitmentRepository
}

func NewOwnerUpdateService(repo *repositories.OwnerUpdateRepository, commitmentRepo *repositories.CommitmentRepository) *OwnerUpdateService {
	return &OwnerUpdateService{repo: repo, commitmentRepo: commitmentRepo}
}

func (s *OwnerUpdateService) Create(req *schemas.OwnerUpdateCreateRequest) (*models.OwnerUpdate, error) {
	commitment, err := s.commitmentRepo.GetByID(req.CommitmentID)
	if err != nil {
		return nil, err
	}
	if commitment == nil {
		return nil, errors.New("commitment not found")
	}

	update := &models.OwnerUpdate{
		CommitmentID: req.CommitmentID,
		Content:      req.Content,
		Author:       req.Author,
	}
	if err := s.repo.Create(update); err != nil {
		return nil, err
	}
	return update, nil
}

func (s *OwnerUpdateService) GetByID(id int) (*models.OwnerUpdate, error) {
	update, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if update == nil {
		return nil, errors.New("owner update not found")
	}
	return update, nil
}

func (s *OwnerUpdateService) GetByCommitmentID(commitmentID int) ([]models.OwnerUpdate, error) {
	return s.repo.GetByCommitmentID(commitmentID)
}

func (s *OwnerUpdateService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
