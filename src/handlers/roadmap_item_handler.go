package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type RoadmapItemHandler struct {
	service *services.RoadmapItemService
}

func NewRoadmapItemHandler(service *services.RoadmapItemService) *RoadmapItemHandler {
	return &RoadmapItemHandler{service: service}
}

func (h *RoadmapItemHandler) Create(c echo.Context) error {
	var req schemas.RoadmapItemCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	item, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.RoadmapItemResponse{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		Stage:       item.Stage,
		TargetDate:  item.TargetDate,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	})
}

func (h *RoadmapItemHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid roadmap item ID",
		})
	}

	item, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.RoadmapItemResponse{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		Stage:       item.Stage,
		TargetDate:  item.TargetDate,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	})
}

func (h *RoadmapItemHandler) GetAll(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	items, total, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.RoadmapItemResponse
	for _, item := range items {
		response = append(response, schemas.RoadmapItemResponse{
			ID:          item.ID,
			Title:       item.Title,
			Description: item.Description,
			Stage:       item.Stage,
			TargetDate:  item.TargetDate,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.RoadmapItemListResponse{
		Items: response,
		Total: total,
	})
}

func (h *RoadmapItemHandler) Update(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid roadmap item ID",
		})
	}

	var req schemas.RoadmapItemUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	item, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.RoadmapItemResponse{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		Stage:       item.Stage,
		TargetDate:  item.TargetDate,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	})
}

func (h *RoadmapItemHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid roadmap item ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Roadmap item deleted successfully",
	})
}
