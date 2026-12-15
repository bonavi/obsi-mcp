package service

import (
	"net/url"
)

// isValidRedirectURI проверяет только форму адреса возврата: абсолютный URL без фрагмента.
// Какие адреса разрешены, решает Authentik: код входа выдаёт он, а не этот фасад
func isValidRedirectURI(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme != "" && parsed.Host != "" && parsed.Fragment == "" && parsed.User == nil
}
