package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"commitment-risk-api/src/config"
	"commitment-risk-api/src/db"
	"commitment-risk-api/src/handlers"
	"commitment-risk-api/src/repositories"
	"commitment-risk-api/src/routes"
	"commitment-risk-api/src/seed"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func setupTestServer(t *testing.T) (*echo.Echo, *sql.DB) {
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

	if err := seed.SeedData(database); err != nil {
		t.Fatalf("Failed to seed database: %v", err)
	}

	customerRepo := repositories.NewCustomerRepository(database)
	roadmapItemRepo := repositories.NewRoadmapItemRepository(database)
	commitmentRepo := repositories.NewCommitmentRepository(database)
	ownerUpdateRepo := repositories.NewOwnerUpdateRepository(database)
	delayEventRepo := repositories.NewDelayEventRepository(database)
	riskScoreRepo := repositories.NewRiskScoreRepository(database)
	communicationNoteRepo := repositories.NewCommunicationNoteRepository(database)
	scoreRuleRepo := repositories.NewScoreRuleRepository(database)

	customerService := services.NewCustomerService(customerRepo)
	roadmapItemService := services.NewRoadmapItemService(roadmapItemRepo)
	commitmentService := services.NewCommitmentService(
		commitmentRepo,
		customerRepo,
		roadmapItemRepo,
		ownerUpdateRepo,
		delayEventRepo,
		riskScoreRepo,
	)
	ownerUpdateService := services.NewOwnerUpdateService(ownerUpdateRepo, commitmentRepo)
	delayEventService := services.NewDelayEventService(delayEventRepo, commitmentRepo)
	riskScoreService := services.NewRiskScoreService(
		riskScoreRepo,
		commitmentRepo,
		customerRepo,
		roadmapItemRepo,
		ownerUpdateRepo,
		delayEventRepo,
		scoreRuleRepo,
	)
	communicationNoteService := services.NewCommunicationNoteService(communicationNoteRepo, customerRepo)
	scoreRuleService := services.NewScoreRuleService(scoreRuleRepo)

	customerHandler := handlers.NewCustomerHandler(customerService)
	roadmapItemHandler := handlers.NewRoadmapItemHandler(roadmapItemService)
	commitmentHandler := handlers.NewCommitmentHandler(commitmentService)
	ownerUpdateHandler := handlers.NewOwnerUpdateHandler(ownerUpdateService)
	delayEventHandler := handlers.NewDelayEventHandler(delayEventService)
	riskScoreHandler := handlers.NewRiskScoreHandler(riskScoreService)
	communicationNoteHandler := handlers.NewCommunicationNoteHandler(communicationNoteService)
	scoreRuleHandler := handlers.NewScoreRuleHandler(scoreRuleService)
	healthHandler := handlers.NewHealthHandler()

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	routes.SetupRoutes(
		e,
		customerHandler,
		roadmapItemHandler,
		commitmentHandler,
		ownerUpdateHandler,
		delayEventHandler,
		riskScoreHandler,
		communicationNoteHandler,
		scoreRuleHandler,
		healthHandler,
	)

	return e, database
}

func teardownTestServer(t *testing.T, database *sql.DB) {
	if err := db.DropTables(database); err != nil {
		t.Logf("Warning: Failed to drop tables: %v", err)
	}
	database.Close()
}

func TestHealthEndpoint(t *testing.T) {
	e, database := setupTestServer(t)
	defer teardownTestServer(t, database)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got %v", response["status"])
	}
}

func TestCustomerCRUD(t *testing.T) {
	e, database := setupTestServer(t)
	defer teardownTestServer(t, database)

	createReq := map[string]interface{}{
		"name":           "新客户",
		"tier":           "premium",
		"contract_value": 1500000,
	}
	body, _ := json.Marshal(createReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/customers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, rec.Code)
	}

	var customer map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &customer)
	customerID := int(customer["id"].(float64))

	req = httptest.NewRequest(http.MethodGet, "/api/v1/customers", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/customers/%d", customerID), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	updateReq := map[string]interface{}{
		"name":           "更新客户",
		"contract_value": 2000000,
	}
	body, _ = json.Marshal(updateReq)
	req = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/customers/%d", customerID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/customers/%d", customerID), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestRiskScoreCalculation(t *testing.T) {
	e, database := setupTestServer(t)
	defer teardownTestServer(t, database)

	calcReq := map[string]interface{}{
		"commitment_id": 1,
	}
	body, _ := json.Marshal(calcReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/risk-scores/calculate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	var riskScore map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &riskScore)

	if riskScore["score"] == nil {
		t.Error("Risk score should not be nil")
	}

	if riskScore["level"] == nil {
		t.Error("Risk level should not be nil")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/risk-scores/leaderboard", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestCommitmentAPI(t *testing.T) {
	e, database := setupTestServer(t)
	defer teardownTestServer(t, database)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/commitments", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &response)

	if response["total"] == nil {
		t.Error("Total should not be nil")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/commitments/1/detail", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestScoreRulesAPI(t *testing.T) {
	e, database := setupTestServer(t)
	defer teardownTestServer(t, database)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/score-rules", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/score-rules/active", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}
}
