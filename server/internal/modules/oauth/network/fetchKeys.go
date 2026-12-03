package network

import (
	"context"
	"crypto"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"server/internal/utils/errors"
)

const maximalJWKSBytes = 1 << 20 // Максимальный размер JWKS

// FetchKeys загружает ключи подписи провайдера: kid → открытый ключ
func (n *OAuthNetwork) FetchKeys(ctx context.Context) (map[string]crypto.PublicKey, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, n.jwksURL, nil)
	if err != nil {
		return nil, errors.InternalServer.Wrap(err)
	}
	response, err := n.client.Do(request)
	if err != nil {
		return nil, errors.InternalServer.Wrap(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errors.InternalServer.New(fmt.Sprintf("JWKS: status %d", response.StatusCode))
	}

	var set struct {
		Keys []jwk `json:"keys"`
	}
	if err = json.NewDecoder(io.LimitReader(response.Body, maximalJWKSBytes)).Decode(&set); err != nil {
		return nil, errors.InternalServer.Wrap(err)
	}

	// Ключи шифрования и незнакомые типы пропускаем
	keys := make(map[string]crypto.PublicKey, len(set.Keys))
	for _, key := range set.Keys {
		if key.Use != "" && key.Use != "sig" {
			continue
		}
		publicKey, err := key.publicKey()
		if err != nil {
			continue
		}
		keys[key.KeyID] = publicKey
	}
	if len(keys) == 0 {
		return nil, errors.InternalServer.New("JWKS: no signing keys")
	}
	return keys, nil
}
