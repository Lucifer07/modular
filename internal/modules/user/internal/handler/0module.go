package handler

import (
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/platform/server"
)

func Module() fx.Option {
	return fx.Options(
		fx.Provide(
			fx.Private,
			NewHTTPHandler,
		),
		fx.Provide(
			fx.Annotate(
				func(h *HTTPHandler) server.RouteRegistrar { return h },
				fx.ResultTags(`group:"http_routes"`),
			),
		),
	)
}
