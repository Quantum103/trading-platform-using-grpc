package grpcapp

import (
	authgrpc "auth/internal/grpc"
	"fmt"
	"log/slog"
	"net"

	grpcserver "google.golang.org/grpc"
)

type App struct {
	log        *slog.Logger
	gRPCServer *grpcserver.Server
	port       int
}

func New(
	log *slog.Logger,
	port int,
	authService authgrpc.Auth,
) *App {
	gRPCServer := grpcserver.NewServer()

	authgrpc.RegisterAuthServer(gRPCServer, authService)

	return &App{
		log:        log,
		gRPCServer: gRPCServer,
		port:       port,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const ap = "grpcapp.Run"

	log := a.log.With(slog.String("ap", ap),
		slog.Int("port", a.port))

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", ap, err)
	}
	log.Info("старт grpc server", slog.String("addr", l.Addr().String()))

	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", ap, err)
	}

	return nil
}

func (a *App) Stop() {
	const ap = "grpcapp.Stop"

	a.log.With(slog.String("ap", ap))

	a.log.With(slog.String("ap", ap)).Info("stop gRPC server", slog.Int("port", a.port))

	a.gRPCServer.GracefulStop()
}
