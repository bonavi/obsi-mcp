package service

import (
	"testing"

	"server/internal/modules/oauth/model"
)

// TestLoopbackPaths проверяет пути возврата: список ограничивает, пустой список пропускает любой путь только на localhost
func TestLoopbackPaths(t *testing.T) {
	limited := NewOAuthService(nil, model.Config{LoopbackRedirects: []string{"/callback"}}) //nolint:exhaustruct
	open := NewOAuthService(nil, model.Config{LoopbackRedirects: nil})                     //nolint:exhaustruct

	cases := []struct {
		service *OAuthService // Сервис с настройкой путей
		raw     string        // Адрес возврата
		want    bool          // Ожидаемый результат
	}{
		{limited, "http://localhost:1/callback", true},
		{limited, "http://localhost:1/callback/3r6wtZ9rD-vc", false},
		{open, "http://127.0.0.1:1/callback/3r6wtZ9rD-vc", true},
		{open, "http://localhost:1/oauth-callback", true},
		{open, "http://evil.example/callback", false},
		{open, "https://localhost:1/callback", false},
		{open, "http://localhost:1/callback?x=1", false},
	}
	for _, testCase := range cases {
		if got := testCase.service.isLoopback(testCase.raw); got != testCase.want {
			t.Errorf("%s: %v", testCase.raw, got)
		}
	}
}
