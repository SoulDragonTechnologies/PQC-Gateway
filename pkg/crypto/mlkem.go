// Author: Pomaika'i L. Pai
package crypto

// #cgo LDFLAGS: -loqs
// #include <oqs/oqs.h>
import "C"

import (
	"fmt"
	"unsafe"
)

// ML-KEM (Kyber768) CGO wrapper.


type MLKEMExchange struct {
	kemName    string
	publicKey  []byte
	privateKey []byte
}

func NewMLKEM768Exchange() (*MLKEMExchange, error) {
	kem := C.CString("ML-KEM-768")
	defer C.free(unsafe.Pointer(kem))

	oqs_kem := C.OQS_KEM_new(kem)
	if oqs_kem == nil {
		return nil, fmt.Errorf("failed to initialize ML-KEM-768")
	}
	defer C.OQS_KEM_free(oqs_kem)

	pubKey := make([]byte, int(oqs_kem.length_public_key))
	privKey := make([]byte, int(oqs_kem.length_secret_key))

	rc := C.OQS_KEM_keypair(oqs_kem, (*C.uint8_t)(&pubKey[0]), (*C.uint8_t)(&privKey[0]))
	if rc != C.OQS_SUCCESS {
		return nil, fmt.Errorf("failed to generate ML-KEM-768 keypair")
	}

	return &MLKEMExchange{
		kemName:    "ML-KEM-768",
		publicKey:  pubKey,
		privateKey: privKey,
	}, nil
}

func (m *MLKEMExchange) GetPublicKey() []byte {
	return m.publicKey
}

func (m *MLKEMExchange) Decapsulate(ciphertext []byte) ([]byte, error) {
	kem := C.CString(m.kemName)
	defer C.free(unsafe.Pointer(kem))

	oqs_kem := C.OQS_KEM_new(kem)
	if oqs_kem == nil {
		return nil, fmt.Errorf("failed to initialize KEM")
	}
	defer C.OQS_KEM_free(oqs_kem)

	sharedSecret := make([]byte, int(oqs_kem.length_shared_secret))
	rc := C.OQS_KEM_decaps(oqs_kem, (*C.uint8_t)(&sharedSecret[0]), (*C.uint8_t)(&ciphertext[0]), (*C.uint8_t)(&m.privateKey[0]))
	if rc != C.OQS_SUCCESS {
		return nil, fmt.Errorf("failed to decapsulate")
	}

	return sharedSecret, nil
}

// Encapsulate generates a shared secret and ciphertext for a peer's public key
func (m *MLKEMExchange) Encapsulate(peerPublicKey []byte) (ciphertext, sharedSecret []byte, err error) {
	kem := C.CString(m.kemName)
	defer C.free(unsafe.Pointer(kem))

	oqs_kem := C.OQS_KEM_new(kem)
	if oqs_kem == nil {
		return nil, nil, fmt.Errorf("failed to initialize KEM")
	}
	defer C.OQS_KEM_free(oqs_kem)

	ciphertext = make([]byte, int(oqs_kem.length_ciphertext))
	sharedSecret = make([]byte, int(oqs_kem.length_shared_secret))

	rc := C.OQS_KEM_encaps(oqs_kem, (*C.uint8_t)(&ciphertext[0]), (*C.uint8_t)(&sharedSecret[0]), (*C.uint8_t)(&peerPublicKey[0]))
	if rc != C.OQS_SUCCESS {
		return nil, nil, fmt.Errorf("failed to encapsulate")
	}

	return ciphertext, sharedSecret, nil
}
