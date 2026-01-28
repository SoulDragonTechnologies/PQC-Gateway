// Author: Pomaika'i L. Pai
package proxy


import (
	"fmt"
	"io"
	"net"
	"pqc-gateway/pkg/crypto"
)

// Handshake protocol:
// 1. Client sends [X25519 Pub (32b)] [ML-KEM-768 Pub (1184b)]
// 2. Server sends [X25519 Pub (32b)] [ML-KEM-768 Ciphertext (1088b)]
// 3. Both compute Hybrid Secret

func PerformHandshake(conn net.Conn, isClient bool) ([]byte, error) {
	if isClient {
		return performClientHandshake(conn)
	}
	return performServerHandshake(conn)
}

func performClientHandshake(conn net.Conn) ([]byte, error) {
	xExchange, _ := crypto.NewX25519Exchange()
	mExchange, _ := crypto.NewMLKEM768Exchange()

	// Send our public keys
	conn.Write(xExchange.GetPublicKey())
	conn.Write(mExchange.GetPublicKey())

	// Receive peer keys
	peerX := make([]byte, 32)
	peerM_CT := make([]byte, 1088) // Ciphertext for ML-KEM-768

	if _, err := io.ReadFull(conn, peerX); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(conn, peerM_CT); err != nil {
		return nil, err
	}

	classical, _ := xExchange.SharedSecret(peerX)
	quantum, _ := mExchange.Decapsulate(peerM_CT)

	return crypto.DeriveSessionKey(classical, quantum, "PQC-Gateway-Handshake")
}

func performServerHandshake(conn net.Conn) ([]byte, error) {
	xExchange, _ := crypto.NewX25519Exchange()
	mExchange, _ := crypto.NewMLKEM768Exchange()

	// 1. Receive Client Keys
	peerX := make([]byte, 32)
	peerM_Pub := make([]byte, 1184) // ML-KEM-768 Public Key Size

	if _, err := io.ReadFull(conn, peerX); err != nil {
		return nil, fmt.Errorf("failed to read client X25519 key: %w", err)
	}
	if _, err := io.ReadFull(conn, peerM_Pub); err != nil {
		return nil, fmt.Errorf("failed to read client ML-KEM key: %w", err)
	}

	// 2. Generate Shared Secrets
	// Classical
	classical, err := xExchange.SharedSecret(peerX)
	if err != nil {
		return nil, fmt.Errorf("X25519 failure: %w", err)
	}

	// Quantum (Encapsulate)
	ciphertext, quantum, err := mExchange.Encapsulate(peerM_Pub)
	if err != nil {
		return nil, fmt.Errorf("ML-KEM failure: %w", err)
	}

	// 3. Send Response (Server X25519 Pub + ML-KEM Ciphertext)
	if _, err := conn.Write(xExchange.GetPublicKey()); err != nil {
		return nil, err
	}
	if _, err := conn.Write(ciphertext); err != nil {
		return nil, err
	}

	// 4. Derive Hybrid Key
	return crypto.DeriveSessionKey(classical, quantum, "PQC-Gateway-Handshake")
}
