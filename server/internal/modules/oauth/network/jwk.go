package network

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"server/internal/utils/errors"
)

// jwk — открытый ключ из JWKS (RFC 7517)
type jwk struct {
	KeyID string `json:"kid"` // Идентификатор ключа
	Type  string `json:"kty"` // RSA или EC
	Use   string `json:"use"` // sig — ключ подписи
	N     string `json:"n"`   // Модуль RSA
	E     string `json:"e"`   // Экспонента RSA
	Curve string `json:"crv"` // Кривая EC
	X     string `json:"x"`   // Координата X EC
	Y     string `json:"y"`   // Координата Y EC
}

// publicKey собирает открытый ключ из полей JWK
func (k jwk) publicKey() (crypto.PublicKey, error) {
	switch k.Type {
	case "RSA":
		modulus, err := decodeBigInt(k.N)
		if err != nil {
			return nil, err
		}
		exponent, err := decodeBigInt(k.E)
		if err != nil {
			return nil, err
		}
		if !exponent.IsInt64() {
			return nil, errors.InternalServer.New("JWKS: bad exponent")
		}
		return &rsa.PublicKey{N: modulus, E: int(exponent.Int64())}, nil
	case "EC":
		curves := map[string]elliptic.Curve{"P-256": elliptic.P256(), "P-384": elliptic.P384(), "P-521": elliptic.P521()}
		curve, ok := curves[k.Curve]
		if !ok {
			return nil, errors.InternalServer.New("JWKS: unknown curve")
		}
		x, err := decodeBigInt(k.X)
		if err != nil {
			return nil, err
		}
		y, err := decodeBigInt(k.Y)
		if err != nil {
			return nil, err
		}
		return &ecdsa.PublicKey{Curve: curve, X: x, Y: y}, nil
	default:
		return nil, errors.InternalServer.New("JWKS: unknown key type")
	}
}
