package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims mendefinisikan payload yang disimpan dalam JWT token.
type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	RoleSlug string `json:"role_slug"`
	jwt.RegisteredClaims
}

var ErrInvalidToken = errors.New("token tidak valid atau sudah kadaluarsa")

// GenerateToken membuat JWT token baru dengan claims user yang diberikan.
func GenerateToken(userID, username, roleSlug, secret string, expiresHours int) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RoleSlug: roleSlug,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiresHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken memvalidasi dan mem-parse JWT token string menjadi Claims.
func ParseToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
