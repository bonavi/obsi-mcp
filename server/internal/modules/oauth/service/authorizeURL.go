package service

import (
	"net/url"
	"slices"
	"strings"
)

// requiredScopes — без offline_access Authentik не выдаёт refresh-токен, и вход нужен бы был каждые 10 минут
var requiredScopes = []string{"openid", "offline_access"}

// AuthorizeURL строит адрес авторизации Authentik из запроса клиента: параметры передаются как есть,
// к scope добавляются обязательные. Остальное (client_id, redirect_uri, PKCE) проверяет Authentik
func (s *OAuthService) AuthorizeURL(query url.Values) string {
	params := url.Values{}
	for key, values := range query {
		params[key] = slices.Clone(values)
	}

	scopes := strings.Fields(params.Get("scope"))
	for _, scope := range requiredScopes {
		if !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}
	params.Set("scope", strings.Join(scopes, " "))

	// resource (RFC 8707) указывает на MCP, а не на провайдера: Authentik его не знает
	params.Del("resource")

	return s.config.AuthorizeURL + "?" + params.Encode()
}
