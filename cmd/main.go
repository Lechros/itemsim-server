package main

import (
	"context"
	"fmt"
	"itemsim-server/internal/application"
	"itemsim-server/internal/config"
	"itemsim-server/internal/infrastructure/repository/inmemory"
	"itemsim-server/internal/presentation/handler"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	echoprometheus "github.com/labstack/echo-prometheus"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// Prometheus registers collectors in the process-wide default registry.
var metrics = echoprometheus.NewMiddleware("echo")

func newServer(cfg *config.Config) (*echo.Echo, error) {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	// CORS
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"https://itemsim.com"},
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

	gearService := application.NewGearService(gearRepository)
	itemService := application.NewItemService(itemRepository)
	setItemService := application.NewSetItemService(setItemRepository)
	exclusiveEquipService := application.NewExclusiveEquipService(exclusiveEquipRepository)
	soulService := application.NewSoulService(soulRepository)

	systemHandler := handler.NewSystemHandler()
	gearHandler := handler.NewGearHandler(gearService)
	itemHandler := handler.NewItemHandler(itemService)
	setItemHandler, err := handler.NewSetItemHandler(setItemService)
	if err != nil {
		return nil, fmt.Errorf("initialize set item handler: %w", err)
	}
	exclusiveEquipHandler, err := handler.NewExclusiveEquipHandler(exclusiveEquipService)
	if err != nil {
		return nil, fmt.Errorf("initialize exclusive equip handler: %w", err)
	}
	soulHandler, err := handler.NewSoulHandler(soulService)
	if err != nil {
		return nil, fmt.Errorf("initialize soul handler: %w", err)
	}

	// Register routes
	handler.RegisterRoutes(e, systemHandler, gearHandler, itemHandler, setItemHandler, exclusiveEquipHandler, soulHandler, cfg)

	return e, nil
}

func main() {
	e, err := newServer(config.NewConfig())
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := echo.StartConfig{
		Address:         ":1323",
		GracefulTimeout: 10 * time.Second,
	}
	if err := server.Start(ctx, e); err != nil {
		log.Fatal(err)
	}
}
