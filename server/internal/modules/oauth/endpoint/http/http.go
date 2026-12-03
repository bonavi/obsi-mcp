// Package http — HTTP-эндпоинты фасада Authorization Server: метаданные, регистрация, авторизация
package http

import (
	stdErrors "errors"
	"net/http"
	"net/url"
	"pkg/log"
	"server/internal/modules/oauth/model"
	oauthService "server/internal/modules/oauth/service"
)

const maximalFormBytes = 64 << 10 // Максимальный размер тела запроса

var _ OAuthService = new(oauthService.OAuthService)

// OAuthService — интерфейс фасада
type OAuthService interface {
	PublicURL() string
	TokenURL() string
	RegisterClient(model.RegisterClientReq) (model.RegisterClientRes, error)
	AuthorizeURL(url.Values) string
}

// OAuthEndpoint — HTTP-обработчики OAuth
type OAuthEndpoint struct {
	oauthService OAuthService // Фасад
}

// NewOAuthEndpoint создает обработчики OAuth
func NewOAuthEndpoint(oauthService OAuthService) *OAuthEndpoint {
	return &OAuthEndpoint{oauthService: oauthService}
}

// Register добавляет маршруты OAuth в mux
func (e *OAuthEndpoint) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", e.Metadata)
	mux.HandleFunc("GET /.well-known/oauth-authorization-server/", e.Metadata)
	mux.HandleFunc("POST /oauth/register", e.RegisterClient)
	mux.HandleFunc("GET /oauth/authorize", e.Authorize)
}

// oauthError извлекает ошибку протокола; любая другая ошибка — server_error с записью в лог
func oauthError(err error) *model.OAuthError {
	var protocolError *model.OAuthError
	if stdErrors.As(err, &protocolError) {
		return protocolError
	}
	log.LogError(err)
	return model.NewOAuthError("server_error", "internal error")
}
