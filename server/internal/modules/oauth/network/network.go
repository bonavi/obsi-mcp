// Package network — запросы к Authentik
package network

import (
	"net/http"
	"time"
)

const requestTimeout = 10 * time.Second // Предельное время запроса ключей

// OAuthNetwork читает ключи подписи провайдера Authentik
type OAuthNetwork struct {
	client  *http.Client // HTTP-клиент
	jwksURL string       // Адрес JWKS провайдера, изнутри кластера
}

// NewOAuthNetwork создает клиента Authentik
func NewOAuthNetwork(jwksURL string) *OAuthNetwork {
	return &OAuthNetwork{
		client:  &http.Client{Timeout: requestTimeout}, //nolint:exhaustruct
		jwksURL: jwksURL,
	}
}
