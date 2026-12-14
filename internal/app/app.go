package app

import (
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/gateway"
	"github.com/Lucifer07/modular/internal/modules/notification"
	"github.com/Lucifer07/modular/internal/modules/user"
	"github.com/Lucifer07/modular/internal/platform"
	"github.com/Lucifer07/modular/internal/platform/config"
	"github.com/Lucifer07/modular/internal/platform/server"
)

// CoreOptions wires platform, domain modules, and gateway without binding network ports.
// Reusable in both production (New) and in-process integration tests.
func CoreOptions(cfg *config.Config) fx.Option {
	return fx.Options(
		fx.Supply(cfg),
		platform.Module(),

		// Register domain modules here.
		// To extract any module into a standalone service later, swap its Module() with a RemoteModule().
		user.Module(),
		notification.Module(),

		// Gateway composes HTTP routes from all registered modules in-process.
		gateway.Module(),
	)
}

// New builds the single fx.App composition root for the Modular Monolith.
func New(cfg *config.Config) *fx.App {
	return fx.New(
		CoreOptions(cfg),
		fx.Invoke(
			server.StartHTTPServer,
			server.StartGRPCServer,
		),
	)
}
