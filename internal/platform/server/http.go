package server

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/Lucifer07/modular/internal/platform/config"
)

// RouteRegistrar is implemented by each domain module that exposes HTTP routes.
// Modules register themselves into fx group "http_routes" so the gateway composes them automatically.
type RouteRegistrar interface {
	RegisterRoutes(router fiber.Router)
}

func NewHTTPApp(cfg *config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		DisableStartupMessage: true,
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    cfg.App.Name,
			"mode":   "modular-monolith",
		})
	})

	return app
}

func StartHTTPServer(lc fx.Lifecycle, app *fiber.App, cfg *config.Config, log *zap.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			log.Info("Starting HTTP server", zap.String("host", cfg.HTTP.Host))
			go func() {
				if err := app.Listen(cfg.HTTP.Host); err != nil {
					log.Error("HTTP server stopped with error", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			log.Info("Shutting down HTTP server")
			return app.Shutdown()
		},
	})
}
