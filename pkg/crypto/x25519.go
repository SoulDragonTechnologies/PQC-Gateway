// Author: Pomaika'i L. Pai
package crypto


import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
)

type X25519Exchange struct {
	privateKey *ecdh.PrivateKey
	publicKey  *ecdh.PublicKey
}

func NewX25519Exchange() (*X25519Exchange, error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate X25519 key: %w", err)
	}
	return &X25519Exchange{
		privateKey: priv,
		publicKey:  priv.PublicKey(),
	}, nil
}

func (x *X25519Exchange) GetPublicKey() []byte {
	return x.publicKey.Bytes()
}

func (x *X25519Exchange) SharedSecret(peerPublic []byte) ([]byte, error) {
	pub, err := ecdh.X25519().NewPublicKey(peerPublic)
	if err != nil {
		return nil, fmt.Errorf("invalid peer public key: %w", err)
	}
	return x.privateKey.ECDH(pub)
}
