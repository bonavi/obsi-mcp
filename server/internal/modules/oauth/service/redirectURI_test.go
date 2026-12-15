package service

import "testing"

// TestRedirectURIForm проверяет, что фасад пропускает любые абсолютные адреса и отсекает мусор
func TestRedirectURIForm(t *testing.T) {
	cases := map[string]bool{
		"https://claude.ai/api/mcp/auth_callback":     true,
		"https://antigravity.google/oauth-callback":   true,
		"http://127.0.0.1:1455/callback/3r6wtZ9rD-vc": true,
		"http://localhost:5555/mcp-oauth-callback":    true,
		"":                                     false,
		"/callback":                            false,
		"http://localhost:1/callback#fragment": false,
		"http://user@localhost:1/callback":     false,
		"not a url":                            false,
	}
	for raw, want := range cases {
		if got := isValidRedirectURI(raw); got != want {
			t.Errorf("%q: %v", raw, got)
		}
	}
}
