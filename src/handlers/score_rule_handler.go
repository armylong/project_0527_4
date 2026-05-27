package handlers

import (
	"net/http"
	"strconv"

	"commitment-risk-api/src/schemas"
	"commitment-risk-api/src/services"

	"github.com/labstack/echo/v4"
)

type ScoreRuleHandler struct {
	service *services.ScoreRuleService
}

func NewScoreRuleHandler(service *services.ScoreRuleService) *ScoreRuleHandler {
	return &ScoreRuleHandler{service: service}
}

func (h *ScoreRuleHandler) Create(c echo.Context) error {
	var req schemas.ScoreRuleCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	rule, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "create_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, schemas.ScoreRuleResponse{
		ID:          rule.ID,
		Name:        rule.Name,
		Description: rule.Description,
		Weight:      rule.Weight,
		Category:    rule.Category,
		IsActive:    rule.IsActive,
		CreatedAt:   rule.CreatedAt,
		UpdatedAt:   rule.UpdatedAt,
	})
}

func (h *ScoreRuleHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid rule ID",
		})
	}

	rule, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.ScoreRuleResponse{
		ID:          rule.ID,
		Name:        rule.Name,
		Description: rule.Description,
		Weight:      rule.Weight,
		Category:    rule.Category,
		IsActive:    rule.IsActive,
		CreatedAt:   rule.CreatedAt,
		UpdatedAt:   rule.UpdatedAt,
	})
}

func (h *ScoreRuleHandler) GetAll(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 20
	}
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	rules, total, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.ScoreRuleResponse
	for _, rule := range rules {
		response = append(response, schemas.ScoreRuleResponse{
			ID:          rule.ID,
			Name:        rule.Name,
			Description: rule.Description,
			Weight:      rule.Weight,
			Category:    rule.Category,
			IsActive:    rule.IsActive,
			CreatedAt:   rule.CreatedAt,
			UpdatedAt:   rule.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.ScoreRuleListResponse{
		Rules: response,
		Total: total,
	})
}

func (h *ScoreRuleHandler) GetActive(c echo.Context) error {
	rules, err := h.service.GetActive()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.ScoreRuleResponse
	for _, rule := range rules {
		response = append(response, schemas.ScoreRuleResponse{
			ID:          rule.ID,
			Name:        rule.Name,
			Description: rule.Description,
			Weight:      rule.Weight,
			Category:    rule.Category,
			IsActive:    rule.IsActive,
			CreatedAt:   rule.CreatedAt,
			UpdatedAt:   rule.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.ScoreRuleListResponse{
		Rules: response,
		Total: len(response),
	})
}

func (h *ScoreRuleHandler) GetByCategory(c echo.Context) error {
	category := c.Param("category")

	rules, err := h.service.GetByCategory(category)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse{
			Error:   "get_failed",
			Message: err.Error(),
		})
	}

	var response []schemas.ScoreRuleResponse
	for _, rule := range rules {
		response = append(response, schemas.ScoreRuleResponse{
			ID:          rule.ID,
			Name:        rule.Name,
			Description: rule.Description,
			Weight:      rule.Weight,
			Category:    rule.Category,
			IsActive:    rule.IsActive,
			CreatedAt:   rule.CreatedAt,
			UpdatedAt:   rule.UpdatedAt,
		})
	}

	return c.JSON(http.StatusOK, schemas.ScoreRuleListResponse{
		Rules: response,
		Total: len(response),
	})
}

func (h *ScoreRuleHandler) Update(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid rule ID",
		})
	}

	var req schemas.ScoreRuleUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	rule, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.ScoreRuleResponse{
		ID:          rule.ID,
		Name:        rule.Name,
		Description: rule.Description,
		Weight:      rule.Weight,
		Category:    rule.Category,
		IsActive:    rule.IsActive,
		CreatedAt:   rule.CreatedAt,
		UpdatedAt:   rule.UpdatedAt,
	})
}

func (h *ScoreRuleHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, schemas.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid rule ID",
		})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusNotFound, schemas.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, schemas.SuccessResponse{
		Message: "Score rule deleted successfully",
	})
}
