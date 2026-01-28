// Author: Pomaika'i L. Pai
package main


import (
	"log"
	"net"
	"pqc-gateway/pkg/crypto"
	"pqc-gateway/pkg/proxy" 
)

func main() {
	target := "localhost:8080"
	log.Printf("Connecting to Quantum-Safe Proxy at %s...", target)

	conn, err := net.Dial("tcp", target)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Perform Handshake as Client
	sessionKey, err := proxy.PerformHandshake(conn, true) // true = acting as client
	if err != nil {
		log.Fatalf("Handshake failed: %v", err)
	}

	log.Printf("SUCCESS! Hybrid Quantum-Safe Session Established.")
	log.Printf("Session Key: %x", sessionKey)

	// Upgrade to Secure Connection
	secureConn, err := crypto.NewSecureConn(conn, sessionKey)
	if err != nil {
		log.Fatalf("Failed to upgrade connection: %v", err)
	}

	log.Println("Sending Encrypted Message: 'Hello Quantum World'")
	if _, err := secureConn.Write([]byte("Hello Quantum World")); err != nil {
		log.Fatalf("Write failed: %v", err)
	}

	// Read Encrypted Echo
	buf := make([]byte, 1024)
	n, err := secureConn.Read(buf)
	if err != nil {
		log.Fatalf("Read failed: %v", err)
	}
	
	log.Printf("Received Encrypted Echo: '%s'", string(buf[:n]))
}
