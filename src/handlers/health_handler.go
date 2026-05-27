package handlers

import (
	"net/http"

	"commitment-risk-api/src/schemas"

	"github.com/labstack/echo/v4"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, schemas.HealthResponse{
		Status:  "ok",
		Version: "1.0.0",
	})
}
