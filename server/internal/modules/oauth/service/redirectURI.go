package service

import (
	"net/url"
	"slices"
)

const (
	hostedCallback = "https://claude.ai/api/mcp/auth_callback" // Адрес возврата приложений Claude
)

// isAllowedRedirectURI пропускает адрес Claude и локальных клиентов. Authentik проверяет то же самое,
// здесь — чтобы клиент с неподходящим адресом узнал об этом при регистрации, а не на странице входа
func (s *OAuthService) isAllowedRedirectURI(raw string) bool {
	return raw == hostedCallback || s.isLoopback(raw)
}

// isLoopback проверяет адрес возврата локального клиента: только localhost и только разрешённые пути
func (s *OAuthService) isLoopback(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "http" || !slices.Contains(s.config.LoopbackRedirects, parsed.Path) || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return false
	}
	return parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1"
}
