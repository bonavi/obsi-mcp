package service

import (
	"server/internal/modules/oauth/model"
)

const (
	maximalNameLength  = 100          // Максимальная длина названия клиента
	maximalRedirectURI = 5            // Максимальное число адресов возврата
	defaultClientName  = "MCP-клиент" // Название, если клиент его не указал
)

// RegisterClient — регистрация-заглушка (RFC 7591): любой клиент получает заранее заведённый
// в Authentik client_id. Так подключение остаётся в один клик, а в Authentik один провайдер на базу
func (s *OAuthService) RegisterClient(req model.RegisterClientReq) (model.RegisterClientRes, error) {
	var res model.RegisterClientRes

	// Проверяем форму адресов возврата. Разрешён ли адрес, проверит Authentik
	if len(req.RedirectURIs) == 0 || len(req.RedirectURIs) > maximalRedirectURI {
		return res, model.NewOAuthError("invalid_redirect_uri", "redirect_uris is required")
	}
	for _, redirectURI := range req.RedirectURIs {
		if !isValidRedirectURI(redirectURI) {
			return res, model.NewOAuthError("invalid_redirect_uri", "redirect_uri is malformed")
		}
	}

	// Приводим название
	name := req.ClientName
	if name == "" {
		name = defaultClientName
	}
	if len([]rune(name)) > maximalNameLength {
		name = string([]rune(name)[:maximalNameLength])
	}

	return model.RegisterClientRes{
		ClientID:                s.config.ClientID,
		ClientName:              name,
		RedirectURIs:            req.RedirectURIs,
		TokenEndpointAuthMethod: "none",
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
	}, nil
}
