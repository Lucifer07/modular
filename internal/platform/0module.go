package platform

import (
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/platform/cache"
	"github.com/Lucifer07/modular/internal/platform/database"
	"github.com/Lucifer07/modular/internal/platform/eventbus"
	"github.com/Lucifer07/modular/internal/platform/logger"
	"github.com/Lucifer07/modular/internal/platform/server"
)

// Module provides all shared technical infrastructure once for the entire monolith.
func Module() fx.Option {
	return fx.Module(
		"platform",
		fx.Provide(
			logger.New,
			eventbus.New,
			database.NewManager,
			func(m *database.Manager) database.Transactor { return m },
			cache.NewMemoryStore,
			server.NewHTTPApp,
			server.NewGRPCServer,
		),
	)
}
