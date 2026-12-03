package network

import (
	"encoding/base64"
	"math/big"
	"server/internal/utils/errors"
)

// decodeBigInt разбирает число в base64url без дополнения
func decodeBigInt(value string) (*big.Int, error) {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(raw) == 0 {
		return nil, errors.InternalServer.New("JWKS: bad number")
	}
	return new(big.Int).SetBytes(raw), nil
}
