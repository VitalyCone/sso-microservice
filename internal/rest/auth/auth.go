package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	ssov1 "github.com/VitalyCone/protos/gen/go/sso"
	"github.com/VitalyCone/sso-microservice/docs"
	"github.com/VitalyCone/sso-microservice/internal/domain/dto"
	"github.com/VitalyCone/sso-microservice/internal/services/auth"
	"github.com/VitalyCone/sso-microservice/internal/services/storage"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)


const mainPath = "/api"
const apiV1 = "/v1"

var validate = validator.New()

type Auth interface {
	Login(
		ctx context.Context,
		email string,
		password string,
		appID int,
	) (token string, err error)

	RegisterNewUser(
		ctx context.Context,
		email string,
		password string,
	) (userID int64, err error)

	IsAdmin(ctx context.Context, userID int64) (bool, error)
}

type serverApi struct {
	router *gin.Engine
	auth Auth
}

func Register(restServer *gin.Engine, auth Auth) {
	s := &serverApi{
		router: restServer,
		auth:   auth,
	}
	//TODO: убрать сваггер выше на уровень
	docs.SwaggerInfo.BasePath = mainPath
	path := s.router.Group(mainPath).Group(apiV1)

	s.router.GET("/", func(g *gin.Context){
		g.JSON(200, "PING")
	})
	path.POST("/login", s.Login)
	path.POST("/register", s.RegisterNewUser)
	path.GET("/user/:id/is_admin", s.IsAdmin)
	//TODO: Доделать роуты

	restServer.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
}
//TODO: Доделать сваггер
// @Summary Login in
// @Schemes
// @Tags Auth
// @Accept json
// @Produce json
// @Param loginRequest body dto.LoginRequest true "req"
// @Router /v1/login [POST]
func (s *serverApi) Login(g *gin.Context){
	var loginRequest dto.LoginRequest
    if err := g.BindJSON(&loginRequest); err != nil {
        g.JSON(400, gin.H{"error": err.Error()})
        return
    }

	token, err := s.auth.Login(g.Request.Context(), loginRequest.Email, loginRequest.Password, loginRequest.AppID)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			g.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response := &ssov1.LoginResponse{
		Token: token,
	}

	g.JSON(200, response)
}

// @Summary Register
// @Schemes
// @Tags Auth
// @Accept json
// @Produce json
// @Param registerRequest body dto.RegisterRequest true "req"
// @Router /v1/register [POST]
func (s *serverApi) RegisterNewUser(g *gin.Context){
	var registerRequest dto.RegisterRequest

    if err := g.BindJSON(&registerRequest); err != nil {
        g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	if err := validate.Struct(registerRequest); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": "invalid request data"})
		return
	}

	userID, err := s.auth.RegisterNewUser(g.Request.Context(), registerRequest.Email, registerRequest.Password)
	if err != nil {
		if errors.Is(err, storage.ErrUserExists){
			g.JSON(http.StatusConflict, gin.H{"error": "user already exists"})
			return
		}
		g.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	response := &ssov1.RegisterResponse{
		UserId: userID,
	}

	g.JSON(200, response)
}

// @Summary Is Admin
// @Schemes
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "user_id"
// @Router /v1/user/{id}/is_admin [GET]
func (s *serverApi) IsAdmin(g *gin.Context){
	id, err := strconv.Atoi(g.Param("id"))
	if err != nil{
		g.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	isAdmin, err := s.auth.IsAdmin(g.Request.Context(), int64(id))
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound){
			g.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		g.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	// response := &ssov1.IsAdminResponse{
	// 	IsAdmin: isAdmin,
	// }

	g.JSON(200, gin.H{"isAdmin": isAdmin})
}