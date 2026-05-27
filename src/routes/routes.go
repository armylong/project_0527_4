package routes

import (
	"commitment-risk-api/src/handlers"

	"github.com/labstack/echo/v4"
)

func SetupRoutes(
	e *echo.Echo,
	customerHandler *handlers.CustomerHandler,
	roadmapItemHandler *handlers.RoadmapItemHandler,
	commitmentHandler *handlers.CommitmentHandler,
	ownerUpdateHandler *handlers.OwnerUpdateHandler,
	delayEventHandler *handlers.DelayEventHandler,
	riskScoreHandler *handlers.RiskScoreHandler,
	communicationNoteHandler *handlers.CommunicationNoteHandler,
	scoreRuleHandler *handlers.ScoreRuleHandler,
	healthHandler *handlers.HealthHandler,
) {
	api := e.Group("/api/v1")

	api.GET("/health", healthHandler.Health)

	customers := api.Group("/customers")
	customers.POST("", customerHandler.Create)
	customers.GET("", customerHandler.GetAll)
	customers.GET("/:id", customerHandler.GetByID)
	customers.PUT("/:id", customerHandler.Update)
	customers.DELETE("/:id", customerHandler.Delete)

	roadmapItems := api.Group("/roadmap-items")
	roadmapItems.POST("", roadmapItemHandler.Create)
	roadmapItems.GET("", roadmapItemHandler.GetAll)
	roadmapItems.GET("/:id", roadmapItemHandler.GetByID)
	roadmapItems.PUT("/:id", roadmapItemHandler.Update)
	roadmapItems.DELETE("/:id", roadmapItemHandler.Delete)

	commitments := api.Group("/commitments")
	commitments.POST("", commitmentHandler.Create)
	commitments.GET("", commitmentHandler.GetAll)
	commitments.GET("/:id", commitmentHandler.GetByID)
	commitments.GET("/:id/detail", commitmentHandler.GetDetail)
	commitments.PUT("/:id", commitmentHandler.Update)
	commitments.DELETE("/:id", commitmentHandler.Delete)
	commitments.GET("/customer/:customer_id", commitmentHandler.GetByCustomerID)

	ownerUpdates := api.Group("/owner-updates")
	ownerUpdates.POST("", ownerUpdateHandler.Create)
	ownerUpdates.GET("/:id", ownerUpdateHandler.GetByID)
	ownerUpdates.DELETE("/:id", ownerUpdateHandler.Delete)
	ownerUpdates.GET("/commitment/:commitment_id", ownerUpdateHandler.GetByCommitmentID)

	delayEvents := api.Group("/delay-events")
	delayEvents.POST("", delayEventHandler.Create)
	delayEvents.GET("/:id", delayEventHandler.GetByID)
	delayEvents.DELETE("/:id", delayEventHandler.Delete)
	delayEvents.GET("/commitment/:commitment_id", delayEventHandler.GetByCommitmentID)

	riskScores := api.Group("/risk-scores")
	riskScores.POST("/calculate", riskScoreHandler.Calculate)
	riskScores.POST("/calculate-all", riskScoreHandler.CalculateAll)
	riskScores.GET("", riskScoreHandler.GetAll)
	riskScores.GET("/leaderboard", riskScoreHandler.GetLeaderboard)
	riskScores.GET("/:id", riskScoreHandler.GetByID)
	riskScores.DELETE("/:id", riskScoreHandler.Delete)
	riskScores.GET("/commitment/:commitment_id", riskScoreHandler.GetByCommitmentID)

	communicationNotes := api.Group("/communication-notes")
	communicationNotes.POST("", communicationNoteHandler.Create)
	communicationNotes.GET("", communicationNoteHandler.GetAll)
	communicationNotes.GET("/:id", communicationNoteHandler.GetByID)
	communicationNotes.DELETE("/:id", communicationNoteHandler.Delete)
	communicationNotes.GET("/customer/:customer_id", communicationNoteHandler.GetByCustomerID)

	scoreRules := api.Group("/score-rules")
	scoreRules.POST("", scoreRuleHandler.Create)
	scoreRules.GET("", scoreRuleHandler.GetAll)
	scoreRules.GET("/active", scoreRuleHandler.GetActive)
	scoreRules.GET("/category/:category", scoreRuleHandler.GetByCategory)
	scoreRules.GET("/:id", scoreRuleHandler.GetByID)
	scoreRules.PUT("/:id", scoreRuleHandler.Update)
	scoreRules.DELETE("/:id", scoreRuleHandler.Delete)
}
