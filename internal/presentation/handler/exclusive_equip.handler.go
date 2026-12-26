package handler

import (
	"itemsim-server/internal/application"
	"net/http"

	"github.com/labstack/echo/v5"
)

type ExclusiveEquipHandler struct {
	allData []byte
}

func NewExclusiveEquipHandler(exclusiveEquipService application.ExclusiveEquipService) (*ExclusiveEquipHandler, error) {
	allData, err := loadStaticJSON(exclusiveEquipService.GetAllDataAsJson)
	if err != nil {
		return nil, err
	}
	return &ExclusiveEquipHandler{
		allData: allData,
	}, nil
}

func (h *ExclusiveEquipHandler) GetAllDataAsJson(c *echo.Context) error {
	return c.JSONBlob(http.StatusOK, h.allData)
}
