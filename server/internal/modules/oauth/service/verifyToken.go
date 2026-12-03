package service

import (
	"context"
	"server/internal/modules/oauth/model"
	"server/internal/utils/errors"

	"github.com/golang-jwt/jwt/v5"
)

// signingMethods — алгоритмы подписи Authentik: RSA или EC, смотря какой ключ у провайдера
var signingMethods = []string{"RS256", "RS384", "RS512", "ES256", "ES384", "ES512"}

// VerifyToken проверяет access-токен Authentik: подпись ключом провайдера, срок, issuer и client_id
func (s *OAuthService) VerifyToken(ctx context.Context, token string) error {
	parser := jwt.NewParser(
		jwt.WithValidMethods(signingMethods),
		jwt.WithIssuer(s.config.Issuer),
		jwt.WithAudience(s.config.ClientID),
		jwt.WithExpirationRequired(),
	)
	_, err := parser.ParseWithClaims(token, &model.Claims{}, func(parsed *jwt.Token) (any, error) { //nolint:exhaustruct
		keyID, _ := parsed.Header["kid"].(string)
		return s.publicKey(ctx, keyID)
	})
	if err != nil {
		return errors.Unauthorized.Wrap(err)
	}
	return nil
}
