package logger

import (
	"go.uber.org/zap"

	"github.com/Lucifer07/modular/internal/platform/config"
)

func New(cfg *config.Config) (*zap.Logger, error) {
	if cfg != nil && cfg.App.Env == "production" {
		return zap.NewProduction()
	}

	return zap.NewDevelopment()
}
