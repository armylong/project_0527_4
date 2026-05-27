package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type CustomerService struct {
	repo *repositories.CustomerRepository
}

func NewCustomerService(repo *repositories.CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) Create(req *schemas.CustomerCreateRequest) (*models.Customer, error) {
	customer := &models.Customer{
		Name:          req.Name,
		Tier:          req.Tier,
		ContractValue: req.ContractValue,
	}
	if err := s.repo.Create(customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) GetByID(id int) (*models.Customer, error) {
	customer, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, errors.New("customer not found")
	}
	return customer, nil
}

func (s *CustomerService) GetAll(limit, offset int) ([]models.Customer, int, error) {
	customers, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, err
	}
	return customers, total, nil
}

func (s *CustomerService) Update(id int, req *schemas.CustomerUpdateRequest) (*models.Customer, error) {
	customer, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, errors.New("customer not found")
	}

	if req.Name != "" {
		customer.Name = req.Name
	}
	if req.Tier != "" {
		customer.Tier = req.Tier
	}
	if req.ContractValue != 0 {
		customer.ContractValue = req.ContractValue
	}

	if err := s.repo.Update(customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
