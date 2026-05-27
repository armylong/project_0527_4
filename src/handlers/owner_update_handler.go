package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type OwnerUpdateHandler struct {
	service *services.OwnerUpdateService
}

func NewOwnerUpdateHandler(service *services.OwnerUpdateService) *OwnerUpdateHandler {
	return &OwnerUpdateHandler{service: service}
}

func (h *OwnerUpdateHandler) Create(c echo.Context) error {
	var req schemas.OwnerUpdateCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	update, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.OwnerUpdateResponse{
		ID:           update.ID,
		CommitmentID: update.CommitmentID,
		Content:      update.Content,
		Author:       update.Author,
		CreatedAt:    update.CreatedAt,
	})
}

func (h *OwnerUpdateHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid update ID",
		})
	}

	update, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.OwnerUpdateResponse{
		ID:           update.ID,
		CommitmentID: update.CommitmentID,
		Content:      update.Content,
		Author:       update.Author,
		CreatedAt:    update.CreatedAt,
	})
}

func (h *OwnerUpdateHandler) GetByCommitmentID(c echo.Context) error {
	commitmentID, err := strconv.Atoi(c.Param("commitment_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_commitment_id",
			Message: "Invalid commitment ID",
		})
	}

	updates, err := h.service.GetByCommitmentID(commitmentID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.OwnerUpdateResponse
	for _, update := range updates {
		response = append(response, schemas.OwnerUpdateResponse{
			ID:           update.ID,
			CommitmentID: update.CommitmentID,
			Content:      update.Content,
			Author:       update.Author,
			CreatedAt:    update.CreatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.OwnerUpdateListResponse{
		Updates: response,
		Total:   len(response),
	})
}

func (h *OwnerUpdateHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid update ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Owner update deleted successfully",
	})
}
