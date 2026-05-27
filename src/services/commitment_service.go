package services

import (
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/schemas"
	"errors"
)

type CommitmentService struct {
	repo              *repositories.CommitmentRepository
	customerRepo      *repositories.CustomerRepository
	roadmapItemRepo   *repositories.RoadmapItemRepository
	ownerUpdateRepo   *repositories.OwnerUpdateRepository
	delayEventRepo    *repositories.DelayEventRepository
	riskScoreRepo     *repositories.RiskScoreRepository
}

func NewCommitmentService(
	repo *repositories.CommitmentRepository,
	customerRepo *repositories.CustomerRepository,
	roadmapItemRepo *repositories.RoadmapItemRepository,
	ownerUpdateRepo *repositories.OwnerUpdateRepository,
	delayEventRepo *repositories.DelayEventRepository,
	riskScoreRepo *repositories.RiskScoreRepository,
) *CommitmentService {
	return &CommitmentService{
		repo:            repo,
		customerRepo:    customerRepo,
		roadmapItemRepo: roadmapItemRepo,
		ownerUpdateRepo: ownerUpdateRepo,
		delayEventRepo:  delayEventRepo,
		riskScoreRepo:   riskScoreRepo,
	}
}

func (s *CommitmentService) Create(req *schemas.CommitmentCreateRequest) (*models.Commitment, error) {
	customer, err := s.customerRepo.GetByID(req.CustomerID)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, errors.New("customer not found")
	}

	item, err := s.roadmapItemRepo.GetByID(req.ItemID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("roadmap item not found")
	}

	status := req.Status
	if status == "" {
		status = models.CommitmentStatusPending
	}

	commitment := &models.Commitment{
		CustomerID:  req.CustomerID,
		ItemID:      req.ItemID,
		Title:       req.Title,
		Description: req.Description,
		WindowEnd:   req.WindowEnd,
		Status:      status,
	}
	if err := s.repo.Create(commitment); err != nil {
		return nil, err
	}
	return commitment, nil
}

func (s *CommitmentService) GetByID(id int) (*models.Commitment, error) {
	commitment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if commitment == nil {
		return nil, errors.New("commitment not found")
	}
	return commitment, nil
}

func (s *CommitmentService) GetAll(limit, offset int) ([]models.Commitment, int, error) {
	commitments, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, err
	}
	return commitments, total, nil
}

func (s *CommitmentService) GetByCustomerID(customerID int) ([]models.Commitment, error) {
	return s.repo.GetByCustomerID(customerID)
}

func (s *CommitmentService) GetDetail(id int) (*schemas.CommitmentDetailResponse, error) {
	commitment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if commitment == nil {
		return nil, errors.New("commitment not found")
	}

	updateCount, _ := s.ownerUpdateRepo.CountByCommitmentID(id)
	delayCount, _ := s.delayEventRepo.CountByCommitmentID(id)
	riskScore, _ := s.riskScoreRepo.GetByCommitmentID(id)

	var riskScoreResp *schemas.RiskScoreResponse
	if riskScore != nil {
		riskScoreResp = &schemas.RiskScoreResponse{
			ID:           riskScore.ID,
			CommitmentID: riskScore.CommitmentID,
			Score:        riskScore.Score,
			Level:        riskScore.Level,
			Reasons:      riskScore.Reasons,
			CalculatedAt: riskScore.CalculatedAt,
		}
	}

	return &schemas.CommitmentDetailResponse{
		Commitment: schemas.CommitmentResponse{
			ID:          commitment.ID,
			CustomerID:  commitment.CustomerID,
			ItemID:      commitment.ItemID,
			Title:       commitment.Title,
			Description: commitment.Description,
			WindowEnd:   commitment.WindowEnd,
			Status:      commitment.Status,
			CreatedAt:   commitment.CreatedAt,
			UpdatedAt:   commitment.UpdatedAt,
		},
		RiskScore:   riskScoreResp,
		UpdateCount: updateCount,
		DelayCount:  delayCount,
	}, nil
}

func (s *CommitmentService) Update(id int, req *schemas.CommitmentUpdateRequest) (*models.Commitment, error) {
	commitment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if commitment == nil {
		return nil, errors.New("commitment not found")
	}

	if req.Title != "" {
		commitment.Title = req.Title
	}
	if req.Description != "" {
		commitment.Description = req.Description
	}
	if !req.WindowEnd.IsZero() {
		commitment.WindowEnd = req.WindowEnd
	}
	if req.Status != "" {
		commitment.Status = req.Status
	}

	if err := s.repo.Update(commitment); err != nil {
		return nil, err
	}
	return commitment, nil
}

func (s *CommitmentService) Delete(id int) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
