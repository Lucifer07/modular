package notification

import (
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/modules/notification/internal/handler"
	"github.com/Lucifer07/modular/internal/modules/notification/internal/service"
	"github.com/Lucifer07/modular/internal/modules/notification/internal/subscriber"
)

// Module wires the notification domain module.
func Module() fx.Option {
	return fx.Module(
		"module.notification",
		service.Module(),
		handler.Module(),
		subscriber.Module(),
		fx.Provide(newContractAdapter),
	)
}
