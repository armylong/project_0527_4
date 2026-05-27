package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type RoadmapItemService struct {
	repo *repositories.RoadmapItemRepository
}

func NewRoadmapItemService(repo *repositories.RoadmapItemRepository) *RoadmapItemService {
	return &RoadmapItemService{repo: repo}
}

func (s *RoadmapItemService) Create(req *schemas.RoadmapItemCreateRequest) (*models.RoadmapItem, error) {
	item := &models.RoadmapItem{
		Title:       req.Title,
		Description: req.Description,
		Stage:       req.Stage,
		TargetDate:  req.TargetDate,
	}
	if err := s.repo.Create(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *RoadmapItemService) GetByID(id int) (*models.RoadmapItem, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("roadmap item not found")
	}
	return item, nil
}

func (s *RoadmapItemService) GetAll(limit, offset int) ([]models.RoadmapItem, int, error) {
	items, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *RoadmapItemService) Update(id int, req *schemas.RoadmapItemUpdateRequest) (*models.RoadmapItem, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("roadmap item not found")
	}

	if req.Title != "" {
		item.Title = req.Title
	}
	if req.Description != "" {
		item.Description = req.Description
	}
	if req.Stage != "" {
		item.Stage = req.Stage
	}
	if !req.TargetDate.IsZero() {
		item.TargetDate = req.TargetDate
	}

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *RoadmapItemService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
