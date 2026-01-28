// Author: Pomaika'i L. Pai
package crypto


import (
	"crypto/sha256"
	"golang.org/x/crypto/hkdf"
	"io"
)

// DeriveSessionKey mixes the classical and quantum shared secrets using HKDF-SHA256.
// This ensures that the resulting key is secure as long as AT LEAST one of the inputs is secure.
func DeriveSessionKey(classical, quantum []byte, info string) ([]byte, error) {
	// Concatenate secrets
	secret := append(classical, quantum...)
	
	hash := sha256.New
	kdf := hkdf.New(hash, secret, nil, []byte(info))
	
	key := make([]byte, 32) // AES-256 key size
	if _, err := io.ReadFull(kdf, key); err != nil {
		return nil, err
	}
	
	return key, nil
}
