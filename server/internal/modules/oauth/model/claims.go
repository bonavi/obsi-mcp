package model

import "github.com/golang-jwt/jwt/v5"

// Claims — поля access-токена Authentik, которые проверяет сервер
type Claims struct {
	jwt.RegisteredClaims
}
