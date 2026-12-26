package handler

import (
	"itemsim-server/internal/application"
	"net/http"

	"github.com/labstack/echo/v5"
)

type ItemHandler struct {
	itemService application.ItemService
}

func NewItemHandler(itemService application.ItemService) *ItemHandler {
	return &ItemHandler{
		itemService: itemService,
	}
}

func (h *ItemHandler) GetIconRawOrigin(c *echo.Context) error {
	id := c.Param("id")
	result, err := h.itemService.GetIconRawOriginById(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.JSON(http.StatusOK, result)
}

func (h *ItemHandler) GetAllIconRawOrigins(c *echo.Context) error {
	idList, err := batchIDs(c)
	if err != nil {
		return err
	}
	result, err := h.itemService.GetAllIconRawOriginsById(idList)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "not found")
	}
	return c.JSON(http.StatusOK, result)
}
