package user

import (
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/modules/user/internal/handler"
	"github.com/Lucifer07/modular/internal/modules/user/internal/repository"
	"github.com/Lucifer07/modular/internal/modules/user/internal/service"
)

// Module wires the user domain module.
func Module() fx.Option {
	return fx.Module(
		"module.user",
		repository.Module(),
		service.Module(),
		handler.Module(),
		fx.Provide(newContractAdapter),
	)
}
