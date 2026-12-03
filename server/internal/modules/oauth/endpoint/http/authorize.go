package http

import "net/http"

// Authorize отправляет браузер на вход в Authentik с теми же параметрами и обязательными scope
func (e *OAuthEndpoint) Authorize(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	http.Redirect(writer, request, e.oauthService.AuthorizeURL(request.URL.Query()), http.StatusFound)
}
