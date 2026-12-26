package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

const maxSearchResults = 100
const maxBatchSize = 100

func searchParams(c *echo.Context) (string, int, error) {
	query := c.QueryParam("query")
	if strings.TrimSpace(query) == "" {
		return "", 0, echo.NewHTTPError(http.StatusBadRequest, "query is required")
	}
	if !c.QueryParams().Has("limit") {
		return query, maxSearchResults, nil
	}
	limit, err := strconv.Atoi(c.QueryParam("limit"))
	if err != nil || limit < 1 || limit > maxSearchResults {
		return "", 0, echo.NewHTTPError(http.StatusBadRequest, "invalid limit")
	}
	return query, limit, nil
}

func batchIDs(c *echo.Context) ([]string, error) {
	raw := c.QueryParam("id")
	if raw == "" {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "ids is required")
	}
	ids := strings.SplitN(raw, ",", maxBatchSize+1)
	if len(ids) > maxBatchSize {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "too many ids")
	}
	for _, id := range ids {
		if id == "" {
			return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid ids")
		}
	}
	return ids, nil
}

func gearIDs(c *echo.Context) ([]int, error) {
	values, err := batchIDs(c)
	if err != nil {
		return nil, err
	}
	ids := make([]int, len(values))
	for i, value := range values {
		id, err := strconv.Atoi(value)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid ids")
		}
		ids[i] = id
	}
	return ids, nil
}
