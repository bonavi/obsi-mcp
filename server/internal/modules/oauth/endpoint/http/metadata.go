package http

import "net/http"

// Metadata отдает метаданные Authorization Server (RFC 8414). issuer — сам MCP, чтобы клиенты
// нашли регистрацию-заглушку; вход и токены — у Authentik
func (e *OAuthEndpoint) Metadata(writer http.ResponseWriter, _ *http.Request) {
	issuer := e.oauthService.PublicURL()
	writeJSON(writer, http.StatusOK, map[string]any{
		"issuer":                                issuer,
		"authorization_endpoint":                issuer + "/oauth/authorize",
		"token_endpoint":                        e.oauthService.TokenURL(),
		"registration_endpoint":                 issuer + "/oauth/register",
		"response_types_supported":              []string{"code"},
		"response_modes_supported":              []string{"query"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none"},
		"scopes_supported":                      []string{"openid", "profile", "offline_access"},
	})
}
