// Package service — фасад Authorization Server над Authentik: метаданные, регистрация и
// авторизация для MCP-клиентов, проверка access-токенов по ключам провайдера
package service

import (
	"context"
	"crypto"
	"server/internal/modules/oauth/model"
	oauthNetwork "server/internal/modules/oauth/network"
	"sync"
	"time"
)

const keysRefreshInterval = time.Minute // Не чаще раза в минуту перечитываем ключи из-за незнакомого kid

var _ OAuthNetwork = new(oauthNetwork.OAuthNetwork)

// OAuthNetwork — запросы к Authentik
type OAuthNetwork interface {
	FetchKeys(context.Context) (map[string]crypto.PublicKey, error)
}

// OAuthService — фасад Authorization Server
type OAuthService struct {
	oauthNetwork  OAuthNetwork                // Authentik
	config        model.Config                // Параметры
	keysLock      sync.Mutex                  // Защищает ключи и время их загрузки
	keys          map[string]crypto.PublicKey // Ключи подписи провайдера по kid
	keysFetchedAt time.Time                   // Когда ключи загружены
}

// NewOAuthService создает фасад
func NewOAuthService(oauthNetwork OAuthNetwork, config model.Config) *OAuthService {
	return &OAuthService{
		oauthNetwork:  oauthNetwork,
		config:        config,
		keysLock:      sync.Mutex{},
		keys:          nil,
		keysFetchedAt: time.Time{},
	}
}

// PublicURL возвращает канонический URL MCP
func (s *OAuthService) PublicURL() string {
	return s.config.PublicURL
}

// TokenURL возвращает адрес выдачи токенов Authentik
func (s *OAuthService) TokenURL() string {
	return s.config.TokenURL
}
