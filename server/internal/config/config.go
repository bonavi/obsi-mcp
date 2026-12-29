package config

import (
	"pkg/env"
	"pkg/log"
	"time"
)

// Config — переменные окружения. Все обязательные: без значения сервис не стартует
type Config struct {
	ServiceName         string `env:"SERVICE_NAME,notEmpty"`  // Имя сервиса в логах
	Environment         string `env:"ENV,notEmpty"`           // Окружение
	IsStackTraceEnabled bool   `env:"IS_STACK_TRACE_ENABLED"` // Признак записи стектрейсов

	Listen struct {
		ServiceHTTP string `env:"LISTEN_SERVICE_HTTP,notEmpty"` // Адрес служебного HTTP-сервера
		MCP         string `env:"LISTEN_MCP,notEmpty"`          // Адрес MCP-сервера
	}

	// MCP-слой: авторизация по OAuth 2.1
	MCP struct {
		PublicURL string `env:"MCP_PUBLIC_URL,notEmpty"` // Канонический публичный URL без завершающего слэша
	}

	// Вход через Authentik: MCP проверяет его access-токены, клиентам отдаёт фасад метаданных и регистрации
	Auth struct {
		Issuer       string `env:"AUTH_ISSUER,notEmpty"`        // issuer провайдера Authentik, https://auth.../application/o/<slug>/
		ClientID     string `env:"AUTH_CLIENT_ID,notEmpty"`     // client_id провайдера: выдаётся клиентам и сверяется с aud
		AuthorizeURL string `env:"AUTH_AUTHORIZE_URL,notEmpty"` // Публичный адрес авторизации Authentik
		TokenURL     string `env:"AUTH_TOKEN_URL,notEmpty"`     // Публичный адрес выдачи токенов Authentik
		JWKSURL      string `env:"AUTH_JWKS_URL,notEmpty"`      // Ключи подписи провайдера, изнутри кластера
	}

	Logger log.LoggerSettingsEnv // Настройки логгера

	Vault struct {
		Directory       string   `env:"VAULT_DIR,notEmpty"`             // Папка с клоном базы
		DenyPaths       []string `env:"VAULT_DENY_PATHS"`               // Папки, недоступные через инструменты; пусто — только скрытые
		ReadExtensions  []string `env:"VAULT_READ_EXTENSIONS,notEmpty"` // Расширения текстовых файлов, доступные через инструменты (.md,.canvas)
		WriteExtensions []string `env:"VAULT_WRITE_EXTENSIONS"`         // Какие из них можно менять; пусто — база только для чтения
	}

	Git struct {
		Remote          string        `env:"GIT_REMOTE,notEmpty"`       // Имя удалённого репозитория
		Branch          string        `env:"GIT_BRANCH,notEmpty"`       // Рабочая ветка
		AuthorName      string        `env:"GIT_AUTHOR_NAME,notEmpty"`  // Имя автора коммитов
		AuthorEmail     string        `env:"GIT_AUTHOR_EMAIL,notEmpty"` // Почта автора коммитов
		SyncInterval    time.Duration `env:"SYNC_INTERVAL,notEmpty"`    // Период синхронизации с удалённым репозиторием
		AutoCommitAfter time.Duration `env:"AUTOCOMMIT_AFTER,notEmpty"` // Возраст правки, после которого сервер коммитит её сам
	}
}

// Load загружает конфиг из переменных окружения
func Load() Config {
	return env.Load[Config]()
}
