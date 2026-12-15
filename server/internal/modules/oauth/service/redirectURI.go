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

// isLoopback проверяет адрес возврата локального клиента: только localhost и только разрешённые пути.
// Пустой список путей — любой путь: Codex добавляет к /callback свой суффикс
func (s *OAuthService) isLoopback(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "http" || !s.isAllowedLoopbackPath(parsed.Path) || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return false
	}
	return parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1"
}

// isAllowedLoopbackPath проверяет путь возврата по списку; пустой список пропускает любой путь
func (s *OAuthService) isAllowedLoopbackPath(path string) bool {
	return len(s.config.LoopbackRedirects) == 0 || slices.Contains(s.config.LoopbackRedirects, path)
}
