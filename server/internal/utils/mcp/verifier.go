package mcp

import (
	"context"
	"fmt"
	"net/http"

	sdkAuth "github.com/modelcontextprotocol/go-sdk/auth"
)

// TokenChecker проверяет access-токен
type TokenChecker interface {
	VerifyToken(context.Context, string) error
}

// NewTokenVerifier проверяет Bearer-токен как access-JWT Authentik.
// Срок проверяет TokenChecker, поэтому Expiration не заполняется (AllowMissingExpiration)
func NewTokenVerifier(tokenChecker TokenChecker) sdkAuth.TokenVerifier {
	return func(ctx context.Context, token string, _ *http.Request) (*sdkAuth.TokenInfo, error) {
		if err := tokenChecker.VerifyToken(ctx, token); err != nil {
			return nil, fmt.Errorf("%w: invalid token", sdkAuth.ErrInvalidToken)
		}
		return &sdkAuth.TokenInfo{}, nil //nolint:exhaustruct
	}
}
