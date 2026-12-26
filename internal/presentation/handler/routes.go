package handler

import (
	"itemsim-server/internal/config"
	"itemsim-server/internal/presentation/middleware"

	echoprometheus "github.com/labstack/echo-prometheus"
	"github.com/labstack/echo/v5"
)

func RegisterRoutes(e *echo.Echo,
	systemHandler *SystemHandler,
	gearHandler *GearHandler,
	itemHandler *ItemHandler,
	setItemHandler *SetItemHandler,
	exclusiveEquipHandler *ExclusiveEquipHandler,
	soulHandler *SoulHandler,
	cfg *config.Config,
) {
	registerSystemRoutes(e, systemHandler, cfg)
	registerGearRoutes(e.Group("/gears"), gearHandler)
	registerItemRoutes(e.Group("/items"), itemHandler)
	registerSetItemRoutes(e.Group("/set-items"), setItemHandler)
	registerExclusiveEquipRoutes(e.Group("/exclusive-equips"), exclusiveEquipHandler)
	registerSoulRoutes(e.Group("/souls"), soulHandler)
}

func registerSystemRoutes(e *echo.Echo, h *SystemHandler, cfg *config.Config) {
	e.GET("/health", h.Healthcheck)
	e.GET("/metrics", echoprometheus.NewHandler(), middleware.BearerAuth(cfg.MetricsPassword))
}

func registerGearRoutes(group *echo.Group, h *GearHandler) {
	group.GET("/search", h.Search)
	group.GET("", h.GetAllData)
	group.GET("/hashes", h.GetAllHashes)
	group.GET("/:id", h.GetData)
	group.GET("/:id/hash", h.GetHash)
	group.GET("/:id/icon/origin", h.GetIconOrigin)
	group.GET("/icon/origins", h.GetAllIconOrigins)
}

func registerItemRoutes(group *echo.Group, h *ItemHandler) {
	group.GET("/:id/raw-icon/origin", h.GetIconRawOrigin)
	group.GET("/raw-icon/origins", h.GetAllIconRawOrigins)
}

func registerSetItemRoutes(group *echo.Group, h *SetItemHandler) {
	group.GET("", h.GetAllDataAsJson)
}

func registerExclusiveEquipRoutes(group *echo.Group, h *ExclusiveEquipHandler) {
	group.GET("", h.GetAllDataAsJson)
}

func registerSoulRoutes(group *echo.Group, h *SoulHandler) {
	group.GET("/search", h.Search)
	group.GET("/:id", h.GetData)
	group.GET("", h.GetAllDataAsJson)
}
