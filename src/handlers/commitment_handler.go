package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type CommitmentHandler struct {
	service *services.CommitmentService
}

func NewCommitmentHandler(service *services.CommitmentService) *CommitmentHandler {
	return &CommitmentHandler{service: service}
}

func (h *CommitmentHandler) Create(c echo.Context) error {
	var req schemas.CommitmentCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	commitment, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.CommitmentResponse{
		ID:          commitment.ID,
		CustomerID:  commitment.CustomerID,
		ItemID:      commitment.ItemID,
		Title:       commitment.Title,
		Description: commitment.Description,
		WindowEnd:   commitment.WindowEnd,
		Status:      commitment.Status,
		CreatedAt:   commitment.CreatedAt,
		UpdatedAt:   commitment.UpdatedAt,
	})
}

func (h *CommitmentHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid commitment ID",
		})
	}

	commitment, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.CommitmentResponse{
		ID:          commitment.ID,
		CustomerID:  commitment.CustomerID,
		ItemID:      commitment.ItemID,
		Title:       commitment.Title,
		Description: commitment.Description,
		WindowEnd:   commitment.WindowEnd,
		Status:      commitment.Status,
		CreatedAt:   commitment.CreatedAt,
		UpdatedAt:   commitment.UpdatedAt,
	})
}

func (h *CommitmentHandler) GetDetail(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid commitment ID",
		})
	}

	detail, err := h.service.GetDetail(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, detail)
}

func (h *CommitmentHandler) GetAll(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	commitments, total, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.CommitmentResponse
	for _, commitment := range commitments {
		response = append(response, schemas.CommitmentResponse{
			ID:          commitment.ID,
			CustomerID:  commitment.CustomerID,
			ItemID:      commitment.ItemID,
			Title:       commitment.Title,
			Description: commitment.Description,
			WindowEnd:   commitment.WindowEnd,
			Status:      commitment.Status,
			CreatedAt:   commitment.CreatedAt,
			UpdatedAt:   commitment.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.CommitmentListResponse{
		Commitments: response,
		Total:       total,
	})
}

func (h *CommitmentHandler) GetByCustomerID(c echo.Context) error {
	customerID, err := strconv.Atoi(c.Param("customer_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_customer_id",
			Message: "Invalid customer ID",
		})
	}

	commitments, err := h.service.GetByCustomerID(customerID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.CommitmentResponse
	for _, commitment := range commitments {
		response = append(response, schemas.CommitmentResponse{
			ID:          commitment.ID,
			CustomerID:  commitment.CustomerID,
			ItemID:      commitment.ItemID,
			Title:       commitment.Title,
			Description: commitment.Description,
			WindowEnd:   commitment.WindowEnd,
			Status:      commitment.Status,
			CreatedAt:   commitment.CreatedAt,
			UpdatedAt:   commitment.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.CommitmentListResponse{
		Commitments: response,
		Total:       len(response),
	})
}

func (h *CommitmentHandler) Update(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid commitment ID",
		})
	}

	var req schemas.CommitmentUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	commitment, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.CommitmentResponse{
		ID:          commitment.ID,
		CustomerID:  commitment.CustomerID,
		ItemID:      commitment.ItemID,
		Title:       commitment.Title,
		Description: commitment.Description,
		WindowEnd:   commitment.WindowEnd,
		Status:      commitment.Status,
		CreatedAt:   commitment.CreatedAt,
		UpdatedAt:   commitment.UpdatedAt,
	})
}

func (h *CommitmentHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid commitment ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Commitment deleted successfully",
	})
}
