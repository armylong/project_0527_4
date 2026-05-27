package main

import (
	"flag"
	"fmt"
	"log"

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

func main() {
	seedFlag := flag.Bool("seed", false, "Run database seeding")
	migrateFlag := flag.Bool("migrate", false, "Run database migrations")
	resetFlag := flag.Bool("reset", false, "Reset database (drop and recreate tables)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	database, err := db.Connect(&cfg.DB)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if *resetFlag {
		log.Println("Resetting database...")
		if err := db.DropTables(database); err != nil {
			log.Fatalf("Failed to drop tables: %v", err)
		}
		log.Println("Database reset completed")
	}

	if *migrateFlag || *resetFlag {
		log.Println("Running migrations...")
		if err := db.Migrate(database); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		log.Println("Migrations completed")
	}

	if *seedFlag || *resetFlag {
		log.Println("Seeding database...")
		if err := seed.SeedData(database); err != nil {
			log.Fatalf("Failed to seed database: %v", err)
		}
		log.Println("Database seeding completed")
	}

	if *seedFlag || *migrateFlag || *resetFlag {
		return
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
	e.Use(middleware.CORS())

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

	serverAddr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", serverAddr)
	if err := e.Start(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
