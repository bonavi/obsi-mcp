package model

// Config — параметры связи с Authentik
type Config struct {
	PublicURL         string   // Канонический URL MCP: resource и issuer метаданных-фасада
	Issuer            string   // issuer провайдера Authentik: с ним сверяется iss токена
	ClientID          string   // client_id провайдера: его получает любой клиент при регистрации, с ним сверяется aud
	AuthorizeURL      string   // Адрес авторизации Authentik
	TokenURL          string   // Адрес выдачи токенов Authentik
	LoopbackRedirects []string // Разрешённые пути возврата локальных клиентов на localhost; пусто — любой путь
}
