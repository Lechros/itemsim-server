package handler

import (
	"itemsim-server/internal/application"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type GearHandler struct {
	gearService application.GearService
}

func NewGearHandler(gearService application.GearService) *GearHandler {
	return &GearHandler{
		gearService: gearService,
	}
}

func (h *GearHandler) Search(c *echo.Context) error {
	query, limit, err := searchParams(c)
	if err != nil {
		return err
	}
	var gearType *int
	if c.QueryParams().Has("type") {
		value, err := strconv.Atoi(c.QueryParam("type"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid type")
		}
		gearType = &value
	}
	results, err := h.gearService.SearchByName(query, gearType, limit)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, results)
}

func (h *GearHandler) GetData(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	result, err := h.gearService.GetDataById(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}

	return c.JSON(http.StatusOK, result)
}

func (h *GearHandler) GetAllData(c *echo.Context) error {
	ids, err := gearIDs(c)
	if err != nil {
		return err
	}
	results, err := h.gearService.GetAllDataById(ids)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	return c.JSON(http.StatusOK, results)
}

func (h *GearHandler) GetHash(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	result, err := h.gearService.GetHashById(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.JSON(http.StatusOK, result)
}

func (h *GearHandler) GetAllHashes(c *echo.Context) error {
	ids, err := gearIDs(c)
	if err != nil {
		return err
	}
	results, err := h.gearService.GetAllHashesById(ids)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	return c.JSON(http.StatusOK, results)
}

func (h *GearHandler) GetIconOrigin(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}
	result, err := h.gearService.GetIconOriginById(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	return c.JSON(http.StatusOK, result)
}

func (h *GearHandler) GetAllIconOrigins(c *echo.Context) error {
	ids, err := gearIDs(c)
	if err != nil {
		return err
	}
	result, err := h.gearService.GetAllIconOriginsById(ids)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "not found")
	}
	return c.JSON(http.StatusOK, result)
}
