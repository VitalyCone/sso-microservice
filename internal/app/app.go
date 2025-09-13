package app

import (
	"log/slog"
	"time"

	grpcapp "github.com/VitalyCone/sso-microservice/internal/app/grpc"
	restapp "github.com/VitalyCone/sso-microservice/internal/app/rest"
)

type App struct{
	GRPCSrv *grpcapp.App
	RESTSrv *restapp.App
}

func New(log *slog.Logger, grpcPort , restPort int, storagePath string, tokenTTL time.Duration) *App{
	grpcApp := grpcapp.New(log, grpcPort, storagePath, tokenTTL)
	restapp := restapp.New(log, restPort, storagePath, tokenTTL)
	return &App{
		GRPCSrv: grpcApp,
		RESTSrv: restapp,
	}
}