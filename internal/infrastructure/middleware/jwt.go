package middleware

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

func GenerateJWT(u *model.User, ExpDuration time.Duration) (string, error) {
	claims := SkyWallClaims{
		ID:       int64(u.Id),
		Username: u.Username,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			// A usual scenario is to set the expiration time relative to the current time
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(ExpDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			NotBefore: jwt.NewNumericDate(time.Now().UTC()),
			Issuer:    "test",
			Subject:   "somebody",
			ID:        "1",
			Audience:  []string{"somebody_else"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(JWTSigningKey)
	if err != nil {
		return "", err
	}
	return ss, nil
}

func ParseJWT(tokenStr string) (*SkyWallClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &SkyWallClaims{}, func(token *jwt.Token) (interface{}, error) {
		return JWTSigningKey, nil
	})
	if err != nil {
		return nil, err
	} else if claims, ok := token.Claims.(*SkyWallClaims); ok {
		return claims, nil
	} else {
		return nil, errors.New("unknown claims type, cannot proceed")
	}
}
