package handler

import (
	"itemsim-server/internal/config"
	"itemsim-server/internal/presentation/middleware"

	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v4"
	cache "github.com/victorspringer/http-cache"
)

func RegisterRoutes(e *echo.Echo,
	systemHandler *SystemHandler,
	gearHandler *GearHandler,
	itemHandler *ItemHandler,
	setItemHandler *SetItemHandler,
	exclusiveEquipHandler *ExclusiveEquipHandler,
	soulHandler *SoulHandler,
	cfg *config.Config,
	cacheClient *cache.Client,
) {
	registerSystemRoutes(e, systemHandler, cfg)
	registerGearRoutes(e.Group("/gears"), gearHandler, cacheClient)
	registerItemRoutes(e.Group("/items"), itemHandler)
	registerSetItemRoutes(e.Group("/set-items"), setItemHandler, cacheClient)
	registerExclusiveEquipRoutes(e.Group("/exclusive-equips"), exclusiveEquipHandler, cacheClient)
	registerSoulRoutes(e.Group("/souls"), soulHandler, cacheClient)
}

func registerSystemRoutes(e *echo.Echo, h *SystemHandler, cfg *config.Config) {
	e.GET("/health", h.Healthcheck)
	e.GET("/metrics", echoprometheus.NewHandler(), middleware.BearerAuth(cfg.MetricsPassword))
}

func registerGearRoutes(group *echo.Group, h *GearHandler, cacheClient *cache.Client) {
	group.GET("/search", h.Search, cached(cacheClient))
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

func registerSetItemRoutes(group *echo.Group, h *SetItemHandler, cacheClient *cache.Client) {
	group.GET("", h.GetAllDataAsJson, cached(cacheClient))
}

func registerExclusiveEquipRoutes(group *echo.Group, h *ExclusiveEquipHandler, cacheClient *cache.Client) {
	group.GET("", h.GetAllDataAsJson, cached(cacheClient))
}

func registerSoulRoutes(group *echo.Group, h *SoulHandler, cacheClient *cache.Client) {
	group.GET("/search", h.Search, cached(cacheClient))
	group.GET("/:id", h.GetData)
	group.GET("", h.GetAllDataAsJson, cached(cacheClient))
}

// Echo normally renders errors after middleware returns. Render them before
// the cache inspects the status, or a failed request can cache an empty 200.
func cached(client *cache.Client) echo.MiddlewareFunc {
	wrap := echo.WrapMiddleware(client.Middleware)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		serve := wrap(func(c echo.Context) error {
			if err := next(c); err != nil {
				c.Error(err)
			}
			return nil
		})
		return func(c echo.Context) error {
			// A cached response includes the previous request's CORS headers.
			// Preserve the origin selected by Echo for the current request.
			res := c.Response()
			origin := res.Header().Get(echo.HeaderAccessControlAllowOrigin)
			res.Before(func() {
				if origin == "" {
					res.Header().Del(echo.HeaderAccessControlAllowOrigin)
				} else {
					res.Header().Set(echo.HeaderAccessControlAllowOrigin, origin)
				}
			})
			return serve(c)
		}
	}
}
