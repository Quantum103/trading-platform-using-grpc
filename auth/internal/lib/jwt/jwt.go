package jwt

import (
	"auth/internal/domain/model"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func NewToken(user model.User, app model.App, duration time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["uid"] = user.ID
	claims["exp"] = time.Now().Add(duration).Unix()
	claims["app_id"] = app.ID

	tokemString, err := token.SignedString([]byte(app.Secret))
	if err != nil {
		return "", err
	}
	return tokemString, nil
}
