package server

import (
	"context"
	"net"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"github.com/Lucifer07/modular/internal/platform/config"
)

func NewGRPCServer() *grpc.Server {
	srv := grpc.NewServer()
	healthSrv := health.NewServer()
	grpc_health_v1.RegisterHealthServer(srv, healthSrv)
	healthSrv.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	return srv
}

func StartGRPCServer(lc fx.Lifecycle, srv *grpc.Server, cfg *config.Config, log *zap.Logger) {
	if !cfg.GRPC.Enabled {
		return
	}

	var lis net.Listener

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			var err error
			lis, err = net.Listen("tcp", cfg.GRPC.Host)
			if err != nil {
				return err
			}
			log.Info("Starting gRPC server", zap.String("host", cfg.GRPC.Host))
			go func() {
				if err := srv.Serve(lis); err != nil {
					log.Error("gRPC server stopped with error", zap.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			log.Info("Shutting down gRPC server")
			srv.GracefulStop()
			if lis != nil {
				_ = lis.Close()
			}
			return nil
		},
	})
}
