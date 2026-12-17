package main

import (
	"context"
	"fmt"
	"itemsim-server/internal/application"
	"itemsim-server/internal/common/search/invindex"
	"itemsim-server/internal/config"
	"itemsim-server/internal/domain/gear"
	"itemsim-server/internal/domain/soul"
	"itemsim-server/internal/infrastructure/repository/inmemory"
	"itemsim-server/internal/presentation/handler"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	cache "github.com/victorspringer/http-cache"
	"github.com/victorspringer/http-cache/adapter/memory"
)

// Prometheus registers collectors in the process-wide default registry.
var metrics = echoprometheus.NewMiddleware("echo")

func newServer(cfg *config.Config) (*echo.Echo, error) {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	// CORS
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"https://itemsim.com", "https://itemsim.pages.dev", "https://next.itemsim.com"},
		AllowMethods: []string{http.MethodGet, http.MethodOptions},
		MaxAge:       86400,
	}))
	// Prometheus
	e.Use(metrics)

	// Initialize repositories
	gearRepository, err := inmemory.NewGearRepository(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize gear repository: %w", err)
	}

	itemRepository, err := inmemory.NewItemRepository(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize item repository: %w", err)
	}

	setItemRepository, err := inmemory.NewSetItemRepository(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize set item repository: %w", err)
	}

	exclusiveEquipRepository, err := inmemory.NewExclusiveEquipRepository(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize exclusive equip repository: %w", err)
	}

	soulRepository, err := inmemory.NewSoulRepository(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize soul repository: %w", err)
	}

	gearSearcher := invindex.NewSearcher[gear.Gear](gearRepository.Count())
	soulSearcher := invindex.NewSearcher[soul.Soul](soulRepository.Count())

	gearService := application.NewGearService(gearRepository, gearSearcher)
	itemService := application.NewItemService(itemRepository)
	setItemService := application.NewSetItemService(setItemRepository)
	exclusiveEquipService := application.NewExclusiveEquipService(exclusiveEquipRepository)
	soulService := application.NewSoulService(soulRepository, soulSearcher)

	systemHandler := handler.NewSystemHandler()
	gearHandler := handler.NewGearHandler(gearService)
	itemHandler := handler.NewItemHandler(itemService)
	setItemHandler := handler.NewSetItemHandler(setItemService)
	exclusiveEquipHandler := handler.NewExclusiveEquipHandler(exclusiveEquipService)
	soulHandler := handler.NewSoulHandler(soulService)

	// Setup response cache
	memcached, err := memory.NewAdapter(
		memory.AdapterWithAlgorithm(memory.LRU),
		memory.AdapterWithCapacity(1<<16),
	)
	if err != nil {
		return nil, err
	}
	cacheClient, err := cache.NewClient(
		cache.ClientWithAdapter(memcached),
		cache.ClientWithTTL(24*time.Hour),
	)
	if err != nil {
		return nil, err
	}

	// Register routes
	handler.RegisterRoutes(e, systemHandler, gearHandler, itemHandler, setItemHandler, exclusiveEquipHandler, soulHandler, cfg, cacheClient)

	return e, nil
}

func main() {
	e, err := newServer(config.NewConfig())
	if err != nil {
		log.Fatal(err)
	}

	// Graceful Shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		if err := e.Start(":1323"); err != http.ErrServerClosed {
			e.Logger.Fatal(err)
		}
	}()

	<-ctx.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}
