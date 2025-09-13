package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/VitalyCone/sso-microservice/internal/domain/models"
	"github.com/VitalyCone/sso-microservice/internal/lib/jwt"
	"github.com/VitalyCone/sso-microservice/internal/services/storage"
	"golang.org/x/crypto/bcrypt"
)

type Auth struct{
	log *slog.Logger
	userSaver UserSaver
	userProvider UserProvider
	appProvider AppProvieder
	tokenTTL time.Duration
}

type UserSaver interface{
	SaveUser(
		ctx context.Context,
		email string,
		passwordHash []byte,
	) (userID int64, err error)
}

type UserProvider interface{
	User(ctx context.Context, email string) (models.User, error)
	IsAdmin(ctx context.Context, userID int64) (bool, error)
}


type AppProvieder interface{
	App(ctx context.Context, appID int) (models.App, error)
}

var(
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// New creates a new Auth service
func New(log *slog.Logger, us UserSaver, up UserProvider, ap AppProvieder, tTTl time.Duration) *Auth{
	return &Auth{
		log: log,
		userSaver: us,
		userProvider: up,
		appProvider: ap,
		tokenTTL: tTTl,
	}
}

// Register registers a new user and returns a token
func (a *Auth) Login(ctx context.Context, email, password string, appID int) (string, error) {
	const op = "auth.Login"
	log := a.log.With(
		slog.String("op", op),
		slog.String("email", email),
	)
	user, err := a.userProvider.User(ctx, email)
	if err != nil {
	    if errors.Is(err, storage.ErrUserNotFound) {
	        log.Warn("user not found", slog.String("error", err.Error()))
	        return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
	    }
		log.Error("failed to get user", slog.String("error", err.Error()))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		log.Info("invalid credentials", slog.String("error", err.Error()))
		return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
	}
	app, err := a.appProvider.App(ctx, appID)
	if err != nil {
		if errors.Is(err, storage.ErrAppNotFound) {
			log.Warn("app not found", slog.String("error", err.Error()))
			return "", fmt.Errorf("%s: %w", op, storage.ErrAppNotFound)
		}
		log.Error("failed to get app", slog.String("error", err.Error()))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	token, err := jwt.NewToken(user, app, a.tokenTTL)
	if err != nil {
	    log.Error("failed to create token", slog.String("error", err.Error()))
	    return "", fmt.Errorf("%s: %w", op, err)
	}
	log.Info("user logged in")
	return token, nil
}

// Register registers a new user and returns a token
func (a *Auth) RegisterNewUser(ctx context.Context, email, password string) (int64, error) {
	const op = "auth.RegisterNewUser"
	log := a.log.With(
		slog.String("op", op),
		slog.String("email", email),
	)
	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("failed to hash password", slog.String("error", err.Error()))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	userID, err := a.userSaver.SaveUser(ctx, email, passHash)
	if err != nil {
		log.Warn("failed to save user", slog.String("error", err.Error()))
		return 0, fmt.Errorf("%s: %w", op, storage.ErrUserExists)
	}

	return userID, nil
}

// IsAdmin checks if the user is an admin
func (a *Auth) IsAdmin (ctx context.Context, userID int64) (bool, error) {
	const op = "auth.isAdmin"
	log := a.log.With(
		slog.String("op", op),
		slog.Int64("userID", userID),
	)

	isAdmin, err := a.userProvider.IsAdmin(ctx, userID)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Warn("user not found", slog.String("error", err.Error()))
			return false, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		log.Error("failed to check if user is admin", slog.String("error", err.Error()))
		return false, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("checked if user is admin", slog.Bool("is_admin", isAdmin))
	return isAdmin, nil
}