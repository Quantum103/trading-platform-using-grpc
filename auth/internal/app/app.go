package app

import (
	grpcapp "auth/internal/app/grpc"
	"auth/internal/config"
	"auth/internal/database"
	auth "auth/internal/services"
	mysql "auth/internal/storage/MySQL"
	"log/slog"
	"time"
)

type App struct {
	GRPCsrv *grpcapp.App
}

func New(log *slog.Logger, grpcPort int, storagePath string, TokenTTL time.Duration, mysqlCfg config.MySQLConfig) *App {
	db, err := database.NewDB(mysqlCfg)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		panic(err)
	}
	storage := mysql.New(db)
	authService := auth.New(log, storage, storage, storage, TokenTTL)
	grpcApp := grpcapp.New(log, grpcPort, authService)

	return &App{
		GRPCsrv: grpcApp,
	}
}
