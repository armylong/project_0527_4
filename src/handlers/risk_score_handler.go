package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type RiskScoreHandler struct {
	service *services.RiskScoreService
}

func NewRiskScoreHandler(service *services.RiskScoreService) *RiskScoreHandler {
	return &RiskScoreHandler{service: service}
}

func (h *RiskScoreHandler) Calculate(c echo.Context) error {
	var req schemas.CalculateRiskRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	score, err := h.service.CalculateRisk(req.CommitmentID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "calculate_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.RiskScoreResponse{
		ID:           score.ID,
		CommitmentID: score.CommitmentID,
		Score:        score.Score,
		Level:        score.Level,
		Reasons:      score.Reasons,
		CalculatedAt: score.CalculatedAt,
	})
}

func (h *RiskScoreHandler) CalculateAll(c echo.Context) error {
	calculated, failed, err := h.service.CalculateAllRisks()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "calculate_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.CalculateAllRiskResponse{
		Calculated: calculated,
		Failed:     failed,
	})
}

func (h *RiskScoreHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid score ID",
		})
	}

	score, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.RiskScoreResponse{
		ID:           score.ID,
		CommitmentID: score.CommitmentID,
		Score:        score.Score,
		Level:        score.Level,
		Reasons:      score.Reasons,
		CalculatedAt: score.CalculatedAt,
	})
}

func (h *RiskScoreHandler) GetByCommitmentID(c echo.Context) error {
	commitmentID, err := strconv.Atoi(c.Param("commitment_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_commitment_id",
			Message: "Invalid commitment ID",
		})
	}

	score, err := h.service.GetByCommitmentID(commitmentID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	if score == nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: "Risk score not found for this commitment",
		})
	}

	return c.JSON(http.StatusOK, schemas.RiskScoreResponse{
		ID:           score.ID,
		CommitmentID: score.CommitmentID,
		Score:        score.Score,
		Level:        score.Level,
		Reasons:      score.Reasons,
		CalculatedAt: score.CalculatedAt,
	})
}

func (h *RiskScoreHandler) GetAll(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	scores, total, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.RiskScoreResponse
	for _, score := range scores {
		response = append(response, schemas.RiskScoreResponse{
			ID:           score.ID,
			CommitmentID: score.CommitmentID,
			Score:        score.Score,
			Level:        score.Level,
			Reasons:      score.Reasons,
			CalculatedAt: score.CalculatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.RiskScoreListResponse{
		Scores: response,
		Total:  total,
	})
}

func (h *RiskScoreHandler) GetLeaderboard(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 10
	}

	leaderboard, err := h.service.GetLeaderboard(limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, leaderboard)
}

func (h *RiskScoreHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid score ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Risk score deleted successfully",
	})
}
