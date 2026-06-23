package auth

import (
	"auth/internal/domain/model"
	"auth/internal/lib/jwt"
	"auth/internal/storage"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Auth struct {
	log         *slog.Logger
	usrSaver    UserSaver
	usrProvider UserProvider
	appProvider AppProvider
	tokenTTL    time.Duration
}

type UserSaver interface {
	SaveUser(
		ctx context.Context,
		email string,
		passHash []byte,
	) (uid int64, err error)
}

type UserProvider interface {
	User(ctx context.Context, email string) (model.User, error)
	IsAdmin(ctx context.Context, userID int64) (bool, error)
}

type AppProvider interface {
	App(ctx context.Context, appID int) (model.App, error)
}

func New(log *slog.Logger, userSaver UserSaver, userProvider UserProvider, appProvider AppProvider, tokenTTL time.Duration) *Auth {
	return &Auth{
		usrSaver:    userSaver,
		usrProvider: userProvider,
		log:         log,
		appProvider: appProvider,
		tokenTTL:    tokenTTL,
	}
}

func (a *Auth) Login(ctx context.Context, email string, password string, appID int) (string, error) {
	const ap = "auth.Login"

	log := a.log.With(
		slog.String("ap", ap),
		slog.String("username", email),
	)

	log.Info("login user")

	user, err := a.usrProvider.User(ctx, email)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			a.log.Warn("user not found")
			return "", fmt.Errorf("%s: %w", ap, ErrInvalidCredentials)
		}
		a.log.Warn("failed")
		return "", fmt.Errorf("%s: %w", ap, err)

	}
	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		a.log.Warn("failed")
		return "", fmt.Errorf("%s: %w", ap, ErrInvalidCredentials)
	}

	app, _ := a.appProvider.App(ctx, appID)
	token, err := jwt.NewToken(user, app, a.tokenTTL)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (a *Auth) RegisterNewUser(ctx context.Context, email string, password string) (int64, error) {
	const ap = "auth.RegisterNewUser"

	log := a.log.With(
		slog.String("ap", ap),
		slog.String("email", email),
	)

	log.Info("register user")
	passhash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("failed to generate pass")
		return 0, fmt.Errorf("%s: %w", ap, err)
	}
	id, err := a.usrSaver.SaveUser(ctx, email, passhash)
	if err != nil {
		log.Error("failed to save pass")
		return 0, fmt.Errorf("%s: %w", ap, err)
	}
	return id, nil
}

func (a *Auth) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	const ap = "auth.RegisterNewUser"

	log := a.log.With(
		slog.String("ap", ap),
		slog.Int64("user_id", userID),
	)

	log.Info("check is admin or not")

	isAdmin, _ := a.usrProvider.IsAdmin(ctx, userID)
	return isAdmin, nil
}
