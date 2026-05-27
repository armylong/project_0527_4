package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type DelayEventHandler struct {
	service *services.DelayEventService
}

func NewDelayEventHandler(service *services.DelayEventService) *DelayEventHandler {
	return &DelayEventHandler{service: service}
}

func (h *DelayEventHandler) Create(c echo.Context) error {
	var req schemas.DelayEventCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	event, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.DelayEventResponse{
		ID:           event.ID,
		CommitmentID: event.CommitmentID,
		Reason:       event.Reason,
		Days:         event.Days,
		CreatedAt:    event.CreatedAt,
	})
}

func (h *DelayEventHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid event ID",
		})
	}

	event, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.DelayEventResponse{
		ID:           event.ID,
		CommitmentID: event.CommitmentID,
		Reason:       event.Reason,
		Days:         event.Days,
		CreatedAt:    event.CreatedAt,
	})
}

func (h *DelayEventHandler) GetByCommitmentID(c echo.Context) error {
	commitmentID, err := strconv.Atoi(c.Param("commitment_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_commitment_id",
			Message: "Invalid commitment ID",
		})
	}

	events, err := h.service.GetByCommitmentID(commitmentID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.DelayEventResponse
	for _, event := range events {
		response = append(response, schemas.DelayEventResponse{
			ID:           event.ID,
			CommitmentID: event.CommitmentID,
			Reason:       event.Reason,
			Days:         event.Days,
			CreatedAt:    event.CreatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.DelayEventListResponse{
		Events: response,
		Total:  len(response),
	})
}

func (h *DelayEventHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid event ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Delay event deleted successfully",
	})
}
