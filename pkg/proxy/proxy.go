// Author: Pomaika'i L. Pai
package proxy


import (
	"fmt"
	"io"
	"log"
	"net"
	"pqc-gateway/pkg/crypto"
)

type Proxy struct {
	ListenAddr string
	TargetAddr string
}

func NewProxy(listen, target string) *Proxy {
	return &Proxy{
		ListenAddr: listen,
		TargetAddr: target,
	}
}

func (p *Proxy) Start() error {
	listener, err := net.Listen("tcp", p.ListenAddr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", p.ListenAddr, err)
	}
	defer listener.Close()

	log.Printf("Proxy listening on %s, targeting %s", p.ListenAddr, p.TargetAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		go p.handleConnection(conn)
	}
}

func (p *Proxy) handleConnection(clientConn net.Conn) {
	defer clientConn.Close()

	targetConn, err := net.Dial("tcp", p.TargetAddr)
	if err != nil {
		log.Printf("Failed to connect to target %s: %v", p.TargetAddr, err)
		return
	}
	defer targetConn.Close()

	// Perform PQC Handshake
	log.Println("Starting PQC Handshake with client...")
	sessionKey, err := PerformHandshake(clientConn, false) // false = acting as server
	if err != nil {
		log.Printf("Handshake failed: %v", err)
		return
	}
	log.Printf("PQC Handshake success! Session Key established: %x", sessionKey[:4]) // Log first 4 bytes

	
	// Wrap connection with ChaCha20-Poly1305
	secureClient, err := crypto.NewSecureConn(clientConn, sessionKey)
	if err != nil {
		log.Printf("Failed to create secure connection: %v", err)
		return
	}
	
	errChan := make(chan error, 2)
	go func() {
		// Read from Target (Unencrypted) -> Encrypt -> Write to Client (Secure)
		_, err := io.Copy(secureClient, targetConn)
		errChan <- err
	}()
	go func() {
		// Read from Client (Secure) -> Decrypt -> Write to Target (Unencrypted)
		_, err := io.Copy(targetConn, secureClient)
		errChan <- err
	}()

	err = <-errChan
	if err != nil && err != io.EOF {
		log.Printf("Connection error: %v", err)
	}
}
