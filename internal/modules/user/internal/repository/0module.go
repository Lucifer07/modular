package repository

import "go.uber.org/fx"

func Module() fx.Option {
	return fx.Options(
		fx.Provide(
			fx.Private,
			NewUserRepository,
		),
	)
}
