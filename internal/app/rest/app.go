package restapp

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/VitalyCone/sso-microservice/internal/services/storage/sqlite"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	authService "github.com/VitalyCone/sso-microservice/internal/services/auth"
	authrest "github.com/VitalyCone/sso-microservice/internal/rest/auth"
)

type App struct{
	log *slog.Logger
	restServer *gin.Engine
	storage *sqlite.Storage
	port int
	srv *http.Server
}

func New(log *slog.Logger, port int, storagePath string, tokenTTL time.Duration) *App {
	sqliteStorage, err := sqlite.New(storagePath)
	if err != nil{
		log.Error("failed to create sqlite storage", slog.String("error", err.Error()))
		return nil
	}
	restServer := gin.Default()
	auth := authService.New(log, sqliteStorage,sqliteStorage,sqliteStorage, tokenTTL)
	authrest.Register(restServer, auth)//TODO: доделать роуты

	return &App{
		log: log,
		restServer: restServer,
		storage: sqliteStorage,
		port: port,
	}
}
func (a *App) MustRun(){
    if err := a.Run(); err != nil{
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "restapp.Run"
	log := a.log.With(
		slog.String("op", op),
		slog.Int("port", a.port),
	)

	a.restServer.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},                                       // Разрешенные источники
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},   // Разрешенные методы
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type", "token"}, // Разрешенные заголовки
		ExposeHeaders:    []string{"Content-Length"},                          // Заголовки, которые могут быть доступны клиенту
		AllowCredentials: true,                                                // Разрешить отправку учетных данных (например, куки)
		MaxAge:           12 * time.Hour,                                      // Время кэширования preflight-запросов
	}))

	a.srv = &http.Server{
		Addr:    fmt.Sprintf(":%d",a.port),
		Handler: a.restServer,
	}

	log.Info("REST server is running", slog.String("port", strconv.Itoa(a.port)), 
		slog.String("swagger", fmt.Sprintf("http://localhost:%d/swagger/index.html",a.port)))

	if err := a.restServer.Run(":" + strconv.Itoa(a.port)); err != nil{
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// func (a *App) InitRoutes(){
//     docs.SwaggerInfo.BasePath = mainPath
// 	// path := a.restServer.Group(mainPath).Group(apiV1)

// 	a.restServer.GET("/", func(g *gin.Context){
// 		g.JSON(200, "PING")
// 	})

// 	//TODO: Доделать роуты

// 	a.restServer.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	
// }

func (a *App) Stop(ctx context.Context) error {
    const op = "restapp.Stop"
	a.log.With(slog.String("op", op)).
		Info("stopping REST server", slog.Int("port", a.port))
	return a.srv.Shutdown(ctx)
}