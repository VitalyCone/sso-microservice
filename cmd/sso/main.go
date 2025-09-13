package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/VitalyCone/sso-microservice/internal/app"
	"github.com/VitalyCone/sso-microservice/internal/config"
	"github.com/sytallax/prettylog"
)

const(
	envLocal = "local"
	envDev = "dev"
	envProd = "prod"
)


func main(){
	cfg := config.MustLoad()
	log := setupLogger(cfg.Env)
	log.Info("starting application", slog.String("env", cfg.Env))
	application := app.New(
		log, cfg.GRPC.Port, cfg.REST.Port, cfg.StoragePass, cfg.TokenTtl,
	)

	go application.GRPCSrv.MustRun()
	go application.RESTSrv.MustRun()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT, syscall.SIGTSTP)
	<- stop
	application.GRPCSrv.Stop()
	application.RESTSrv.Stop(context.Background())
	log.Info("stop gratefully")
}

func setupLogger(env string) *slog.Logger{
	var log *slog.Logger
	switch env{
	case envLocal:
		prettyHandler := prettylog.NewHandler(&slog.HandlerOptions{
			Level:       slog.LevelDebug,
			AddSource:   false,
			ReplaceAttr: nil,
		})
		log = slog.New(prettyHandler)
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)	
	case envProd:
	log = slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
	)	
	}
	return log
}