package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type CustomerHandler struct {
	service *services.CustomerService
}

func NewCustomerHandler(service *services.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

func (h *CustomerHandler) Create(c echo.Context) error {
	var req schemas.CustomerCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	customer, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.CustomerResponse{
		ID:            customer.ID,
		Name:          customer.Name,
		Tier:          customer.Tier,
		ContractValue: customer.ContractValue,
		CreatedAt:     customer.CreatedAt,
		UpdatedAt:     customer.UpdatedAt,
	})
}

func (h *CustomerHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid customer ID",
		})
	}

	customer, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.CustomerResponse{
		ID:            customer.ID,
		Name:          customer.Name,
		Tier:          customer.Tier,
		ContractValue: customer.ContractValue,
		CreatedAt:     customer.CreatedAt,
		UpdatedAt:     customer.UpdatedAt,
	})
}

func (h *CustomerHandler) GetAll(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	customers, total, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.CustomerResponse
	for _, customer := range customers {
		response = append(response, schemas.CustomerResponse{
			ID:            customer.ID,
			Name:          customer.Name,
			Tier:          customer.Tier,
			ContractValue: customer.ContractValue,
			CreatedAt:     customer.CreatedAt,
			UpdatedAt:     customer.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.CustomerListResponse{
		Customers: response,
		Total:     total,
	})
}

func (h *CustomerHandler) Update(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid customer ID",
		})
	}

	var req schemas.CustomerUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	customer, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.CustomerResponse{
		ID:            customer.ID,
		Name:          customer.Name,
		Tier:          customer.Tier,
		ContractValue: customer.ContractValue,
		CreatedAt:     customer.CreatedAt,
		UpdatedAt:     customer.UpdatedAt,
	})
}

func (h *CustomerHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid customer ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Customer deleted successfully",
	})
}
