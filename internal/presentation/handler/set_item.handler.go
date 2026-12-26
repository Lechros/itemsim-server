package handler

import (
	"itemsim-server/internal/application"
	"net/http"

	"github.com/labstack/echo/v5"
)

type SetItemHandler struct {
	allData []byte
}

func NewSetItemHandler(setItemService application.SetItemService) (*SetItemHandler, error) {
	allData, err := loadStaticJSON(setItemService.GetAllDataAsJson)
	if err != nil {
		return nil, err
	}
	return &SetItemHandler{
		allData: allData,
	}, nil
}

func (h *SetItemHandler) GetAllDataAsJson(c *echo.Context) error {
	return c.JSONBlob(http.StatusOK, h.allData)
}
