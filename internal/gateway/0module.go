package gateway

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/platform/server"
)

type routeParams struct {
	fx.In

	App        *fiber.App
	Registrars []server.RouteRegistrar `group:"http_routes"`
}

func registerAllRoutes(p routeParams) {
	v1 := p.App.Group("/api/v1")
	for _, r := range p.Registrars {
		r.RegisterRoutes(v1)
	}
}

// Module composes HTTP routes from every registered domain module in-process (no gRPC network hop).
func Module() fx.Option {
	return fx.Module(
		"gateway",
		fx.Invoke(registerAllRoutes),
	)
}
