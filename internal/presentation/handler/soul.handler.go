package handler

import (
	"itemsim-server/internal/application"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type SoulHandler struct {
	soulService application.SoulService
	allData     []byte
}

func NewSoulHandler(soulService application.SoulService) (*SoulHandler, error) {
	allData, err := loadStaticJSON(soulService.GetAllDataAsJson)
	if err != nil {
		return nil, err
	}
	return &SoulHandler{
		soulService: soulService,
		allData:     allData,
	}, nil
}

func (h *SoulHandler) GetAllDataAsJson(c *echo.Context) error {
	return c.JSONBlob(http.StatusOK, h.allData)
}

func (h *SoulHandler) Search(c *echo.Context) error {
	query, limit, err := searchParams(c)
	if err != nil {
		return err
	}
	var magnificent *bool
	if value := c.QueryParam("magnificent"); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid magnificent")
		}
		magnificent = &parsed
	}
	results, err := h.soulService.SearchByName(query, magnificent, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, results)
}

func (h *SoulHandler) GetData(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	result, err := h.soulService.GetDataById(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.JSON(http.StatusOK, result)
}
