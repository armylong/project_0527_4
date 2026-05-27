package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type CommunicationNoteHandler struct {
	service *services.CommunicationNoteService
}

func NewCommunicationNoteHandler(service *services.CommunicationNoteService) *CommunicationNoteHandler {
	return &CommunicationNoteHandler{service: service}
}

func (h *CommunicationNoteHandler) Create(c echo.Context) error {
	var req schemas.CommunicationNoteCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	note, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.CommunicationNoteResponse{
		ID:         note.ID,
		CustomerID: note.CustomerID,
		Summary:    note.Summary,
		Author:     note.Author,
		Type:       note.Type,
		CreatedAt:  note.CreatedAt,
	})
}

func (h *CommunicationNoteHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid note ID",
		})
	}

	note, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.CommunicationNoteResponse{
		ID:         note.ID,
		CustomerID: note.CustomerID,
		Summary:    note.Summary,
		Author:     note.Author,
		Type:       note.Type,
		CreatedAt:  note.CreatedAt,
	})
}

func (h *CommunicationNoteHandler) GetByCustomerID(c echo.Context) error {
	customerID, err := strconv.Atoi(c.Param("customer_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_customer_id",
			Message: "Invalid customer ID",
		})
	}

	notes, err := h.service.GetByCustomerID(customerID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.CommunicationNoteResponse
	for _, note := range notes {
		response = append(response, schemas.CommunicationNoteResponse{
			ID:         note.ID,
			CustomerID: note.CustomerID,
			Summary:    note.Summary,
			Author:     note.Author,
			Type:       note.Type,
			CreatedAt:  note.CreatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.CommunicationNoteListResponse{
		Notes: response,
		Total: len(response),
	})
}

func (h *CommunicationNoteHandler) GetAll(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	notes, total, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.CommunicationNoteResponse
	for _, note := range notes {
		response = append(response, schemas.CommunicationNoteResponse{
			ID:         note.ID,
			CustomerID: note.CustomerID,
			Summary:    note.Summary,
			Author:     note.Author,
			Type:       note.Type,
			CreatedAt:  note.CreatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.CommunicationNoteListResponse{
		Notes: response,
		Total: total,
	})
}

func (h *CommunicationNoteHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid note ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Communication note deleted successfully",
	})
}
