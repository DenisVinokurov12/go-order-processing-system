package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret string
	ttl    time.Duration
}

func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{secret: secret, ttl: ttl}
}

func (t *JWTManager) GenerateToken(userId string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userId,
		"exp": time.Now().Add(t.ttl).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(t.secret))
}

func (t *JWTManager) ParseToken(token string) (string, error) {
	tokenParsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(t.secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return "", err
	}

	claims, ok := tokenParsed.Claims.(jwt.MapClaims)

	if !ok || !tokenParsed.Valid {
		return "", fmt.Errorf("invalid token")
	}

	subRaw, ok := claims["sub"]
	if !ok {
		return "", fmt.Errorf("sub not found in claims")
	}

	sub, ok := subRaw.(string)
	if !ok {
		return "", fmt.Errorf("sub is not string")
	}

	return sub, nil
}
