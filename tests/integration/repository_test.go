package integration

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"commitment-risk-api/src/config"
	"commitment-risk-api/src/db"
	"commitment-risk-api/src/models"
	"commitment-risk-api/src/repositories"
)

func setupTestDB(t *testing.T) *sql.DB {
	cfg := &config.DBConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "commitment_user",
		Password: "commitment_pass",
		Name:     "commitment_risk",
	}

	database, err := db.Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.DropTables(database); err != nil {
		t.Fatalf("Failed to drop tables: %v", err)
	}

	if err := db.Migrate(database); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return database
}

func teardownTestDB(t *testing.T, database *sql.DB) {
	if err := db.DropTables(database); err != nil {
		t.Logf("Warning: Failed to drop tables: %v", err)
	}
	database.Close()
}

func TestCustomerRepository(t *testing.T) {
	database := setupTestDB(t)
	defer teardownTestDB(t, database)

	repo := repositories.NewCustomerRepository(database)

	customer := &models.Customer{
		Name:          "测试客户",
		Tier:          models.CustomerTierPremium,
		ContractValue: 1000000,
	}

	err := repo.Create(customer)
	if err != nil {
		t.Fatalf("Failed to create customer: %v", err)
	}

	if customer.ID == 0 {
		t.Error("Customer ID should not be zero after creation")
	}

	retrieved, err := repo.GetByID(customer.ID)
	if err != nil {
		t.Fatalf("Failed to get customer: %v", err)
	}

	if retrieved.Name != customer.Name {
		t.Errorf("Expected name %s, got %s", customer.Name, retrieved.Name)
	}

	customers, err := repo.GetAll(10, 0)
	if err != nil {
		t.Fatalf("Failed to get all customers: %v", err)
	}

	if len(customers) != 1 {
		t.Errorf("Expected 1 customer, got %d", len(customers))
	}

	err = repo.Delete(customer.ID)
	if err != nil {
		t.Fatalf("Failed to delete customer: %v", err)
	}

	deleted, err := repo.GetByID(customer.ID)
	if err != nil {
		t.Fatalf("Error checking deleted customer: %v", err)
	}

	if deleted != nil {
		t.Error("Customer should be deleted")
	}
}

func TestRoadmapItemRepository(t *testing.T) {
	database := setupTestDB(t)
	defer teardownTestDB(t, database)

	repo := repositories.NewRoadmapItemRepository(database)

	item := &models.RoadmapItem{
		Title:       "测试路线图",
		Description: "测试描述",
		Stage:       models.StageDevelopment,
		TargetDate:  time.Now().AddDate(0, 1, 0),
	}

	err := repo.Create(item)
	if err != nil {
		t.Fatalf("Failed to create roadmap item: %v", err)
	}

	if item.ID == 0 {
		t.Error("Roadmap item ID should not be zero after creation")
	}

	retrieved, err := repo.GetByID(item.ID)
	if err != nil {
		t.Fatalf("Failed to get roadmap item: %v", err)
	}

	if retrieved.Title != item.Title {
		t.Errorf("Expected title %s, got %s", item.Title, retrieved.Title)
	}
}

func TestCommitmentRepository(t *testing.T) {
	database := setupTestDB(t)
	defer teardownTestDB(t, database)

	customerRepo := repositories.NewCustomerRepository(database)
	roadmapRepo := repositories.NewRoadmapItemRepository(database)
	commitmentRepo := repositories.NewCommitmentRepository(database)

	customer := &models.Customer{
		Name:          "测试客户",
		Tier:          models.CustomerTierStandard,
		ContractValue: 500000,
	}
	if err := customerRepo.Create(customer); err != nil {
		t.Fatalf("Failed to create customer: %v", err)
	}

	item := &models.RoadmapItem{
		Title:       "测试路线图",
		Stage:       models.StagePlanning,
		TargetDate:  time.Now().AddDate(0, 2, 0),
	}
	if err := roadmapRepo.Create(item); err != nil {
		t.Fatalf("Failed to create roadmap item: %v", err)
	}

	commitment := &models.Commitment{
		CustomerID:  customer.ID,
		ItemID:      item.ID,
		Title:       "测试承诺",
		Description: "测试承诺描述",
		WindowEnd:   time.Now().AddDate(0, 0, 10),
		Status:      models.CommitmentStatusPending,
	}

	err := commitmentRepo.Create(commitment)
	if err != nil {
		t.Fatalf("Failed to create commitment: %v", err)
	}

	if commitment.ID == 0 {
		t.Error("Commitment ID should not be zero after creation")
	}

	commitments, err := commitmentRepo.GetByCustomerID(customer.ID)
	if err != nil {
		t.Fatalf("Failed to get commitments by customer: %v", err)
	}

	if len(commitments) != 1 {
		t.Errorf("Expected 1 commitment, got %d", len(commitments))
	}
}

func TestRiskScoreRepository(t *testing.T) {
	database := setupTestDB(t)
	defer teardownTestDB(t, database)

	customerRepo := repositories.NewCustomerRepository(database)
	roadmapRepo := repositories.NewRoadmapItemRepository(database)
	commitmentRepo := repositories.NewCommitmentRepository(database)
	riskScoreRepo := repositories.NewRiskScoreRepository(database)

	customer := &models.Customer{
		Name:          "测试客户",
		Tier:          models.CustomerTierEnterprise,
		ContractValue: 2000000,
	}
	customerRepo.Create(customer)

	item := &models.RoadmapItem{
		Title:      "测试路线图",
		Stage:      models.StageTesting,
		TargetDate: time.Now().AddDate(0, 1, 0),
	}
	roadmapRepo.Create(item)

	commitment := &models.Commitment{
		CustomerID: customer.ID,
		ItemID:     item.ID,
		Title:      "测试承诺",
		WindowEnd:  time.Now().AddDate(0, 0, 5),
		Status:     models.CommitmentStatusInProgress,
	}
	commitmentRepo.Create(commitment)

	riskScore := &models.RiskScore{
		CommitmentID: commitment.ID,
		Score:        65.5,
		Level:        models.RiskLevelHigh,
		Reasons:      "测试原因",
	}

	err := riskScoreRepo.Create(riskScore)
	if err != nil {
		t.Fatalf("Failed to create risk score: %v", err)
	}

	retrieved, err := riskScoreRepo.GetByCommitmentID(commitment.ID)
	if err != nil {
		t.Fatalf("Failed to get risk score: %v", err)
	}

	if retrieved.Score != riskScore.Score {
		t.Errorf("Expected score %f, got %f", riskScore.Score, retrieved.Score)
	}

	newScore := &models.RiskScore{
		CommitmentID: commitment.ID,
		Score:        75.0,
		Level:        models.RiskLevelHigh,
		Reasons:      "更新原因",
	}
	err = riskScoreRepo.Upsert(newScore)
	if err != nil {
		t.Fatalf("Failed to upsert risk score: %v", err)
	}

	updated, err := riskScoreRepo.GetByCommitmentID(commitment.ID)
	if err != nil {
		t.Fatalf("Failed to get updated risk score: %v", err)
	}

	if updated.Score != newScore.Score {
		t.Errorf("Expected updated score %f, got %f", newScore.Score, updated.Score)
	}

	fmt.Printf("Risk score test passed: score=%f, level=%s\n", updated.Score, updated.Level)
}
