// Author: Pomaika'i L. Pai
package crypto


import (
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"golang.org/x/crypto/chacha20poly1305"
)

// SecureConn wraps a net.Conn with ChaCha20-Poly1305 encryption
type SecureConn struct {
	net.Conn
	aead cipher.AEAD
}

func NewSecureConn(conn net.Conn, key []byte) (*SecureConn, error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	return &SecureConn{
		Conn: conn,
		aead: aead,
	}, nil
}

// Write encrypts the data and sends it as [Length (4b)] [Nonce (12b)] [Ciphertext]
func (s *SecureConn) Write(b []byte) (int, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return 0, err
	}

	ciphertext := s.aead.Seal(nil, nonce, b, nil)

	// Prepare packet: [Length 4B] [Nonce 12B] [Ciphertext]
	packetLen := 4 + len(nonce) + len(ciphertext)
	packet := make([]byte, packetLen)

	binary.BigEndian.PutUint32(packet[0:4], uint32(len(nonce)+len(ciphertext)))
	copy(packet[4:], nonce)
	copy(packet[4+len(nonce):], ciphertext)

	// Send execution
	if _, err := s.Conn.Write(packet); err != nil {
		return 0, err
	}

	return len(b), nil
}

// Read reads a packet, decrypts it, and returns plaintext
// Note: This is a simplified implementation that assumes full packets are read.
// In a production specificiation, you'd handle buffering partial packets.
func (s *SecureConn) Read(b []byte) (int, error) {
	// Read Length Header
	header := make([]byte, 4)
	if _, err := io.ReadFull(s.Conn, header); err != nil {
		return 0, err
	}
	payloadLen := binary.BigEndian.Uint32(header)

	// Read Payload (Nonce + Ciphertext)
	payload := make([]byte, payloadLen)
	if _, err := io.ReadFull(s.Conn, payload); err != nil {
		return 0, err
	}

	nonceSize := s.aead.NonceSize()
	if len(payload) < nonceSize {
		return 0, fmt.Errorf("payload too short")
	}

	nonce := payload[:nonceSize]
	ciphertext := payload[nonceSize:]

	plaintext, err := s.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return 0, fmt.Errorf("decryption failed: %w", err)
	}

	// Copy to destination buffer
	return copy(b, plaintext), nil
}
