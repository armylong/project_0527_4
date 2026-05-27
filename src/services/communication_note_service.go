package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type CommunicationNoteService struct {
	repo        *repositories.CommunicationNoteRepository
	customerRepo *repositories.CustomerRepository
}

func NewCommunicationNoteService(repo *repositories.CommunicationNoteRepository, customerRepo *repositories.CustomerRepository) *CommunicationNoteService {
	return &CommunicationNoteService{repo: repo, customerRepo: customerRepo}
}

func (s *CommunicationNoteService) Create(req *schemas.CommunicationNoteCreateRequest) (*models.CommunicationNote, error) {
	customer, err := s.customerRepo.GetByID(req.CustomerID)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, errors.New("customer not found")
	}

	note := &models.CommunicationNote{
		CustomerID: req.CustomerID,
		Summary:    req.Summary,
		Author:     req.Author,
		Type:       req.Type,
	}
	if err := s.repo.Create(note); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *CommunicationNoteService) GetByID(id int) (*models.CommunicationNote, error) {
	note, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if note == nil {
		return nil, errors.New("communication note not found")
	}
	return note, nil
}

func (s *CommunicationNoteService) GetByCustomerID(customerID int) ([]models.CommunicationNote, error) {
	return s.repo.GetByCustomerID(customerID)
}

func (s *CommunicationNoteService) GetAll(limit, offset int) ([]models.CommunicationNote, int, error) {
	notes, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return notes, len(notes), nil
}

func (s *CommunicationNoteService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
