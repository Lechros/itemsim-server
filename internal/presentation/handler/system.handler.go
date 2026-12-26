package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type SystemHandler struct{}

func NewSystemHandler() *SystemHandler {
	return &SystemHandler{}
}

func (h *SystemHandler) Healthcheck(c *echo.Context) error {
	return c.String(http.StatusOK, "OK")
}
