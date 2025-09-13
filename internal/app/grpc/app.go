package grpcapp

import (
	"fmt"
	"log/slog"
	"net"
	"time"

	authgrpc "github.com/VitalyCone/sso-microservice/internal/grpc/auth"
	authService "github.com/VitalyCone/sso-microservice/internal/services/auth"
	"github.com/VitalyCone/sso-microservice/internal/services/storage/sqlite"
	"google.golang.org/grpc"
)

type App struct{
	log *slog.Logger
	gRPCServer *grpc.Server
	storage *sqlite.Storage
	port int
}

func New(log *slog.Logger, port int, storagePath string, tokenTTL time.Duration) *App{
	gRPCServer := grpc.NewServer()

	sqliteStorage, err := sqlite.New(storagePath)
	if err != nil{
		log.Error("failed to create sqlite storage", slog.String("error", err.Error()))
		return nil
	}
	auth := authService.New(log, sqliteStorage, sqliteStorage, sqliteStorage, tokenTTL)
	authgrpc.Register(gRPCServer, auth)

	return &App{
		log: log,
		port: port,
		gRPCServer: gRPCServer,
	}
}

func (a *App) MustRun(){
	if err := a.Run(); err != nil{
		panic(err)
	}
}

func (a *App) Run() error{
	const op = "grpcapp.Run"
	log := a.log.With(
		slog.String("op", op),
		slog.Int("port", a.port),
	)
	l, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", a.port))
	if err != nil{
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("gRPC server is running : ", slog.String("addr", l.Addr().String()))

	if err := a.gRPCServer.Serve(l); err != nil{
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *App) Stop(){
	const op = "grpcapp.Stop"
	a.log.With(slog.String("op", op)).
		Info("stopping gRPC server", slog.Int("port", a.port))
	a.gRPCServer.GracefulStop()
}