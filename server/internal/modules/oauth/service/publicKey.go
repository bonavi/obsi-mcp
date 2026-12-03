package service

import (
	"context"
	"crypto"
	"server/internal/utils/errors"
	"time"
)

// publicKey возвращает ключ подписи по kid. Незнакомый kid — повод перечитать JWKS (Authentik сменил ключ),
// но не чаще keysRefreshInterval: иначе мусорные токены превратились бы в поток запросов к Authentik
func (s *OAuthService) publicKey(ctx context.Context, keyID string) (crypto.PublicKey, error) {
	s.keysLock.Lock()
	defer s.keysLock.Unlock()

	if key, ok := s.keys[keyID]; ok {
		return key, nil
	}
	if time.Since(s.keysFetchedAt) < keysRefreshInterval {
		return nil, errors.Unauthorized.New("unknown signing key")
	}

	keys, err := s.oauthNetwork.FetchKeys(ctx)
	s.keysFetchedAt = time.Now()
	if err != nil {
		return nil, err
	}
	s.keys = keys

	if key, ok := s.keys[keyID]; ok {
		return key, nil
	}
	return nil, errors.Unauthorized.New("unknown signing key")
}
