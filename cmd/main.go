// Author: Pomaika'i L. Pai
package main


import (
	"io"
	"log"
	"net"
	"pqc-gateway/pkg/proxy"
)

func main() {
	log.Println("PQC-Gateway (Quantum-Safe Proxy) starting...")

	// Default config for demo
	targetAddr := "localhost:8081"
	
	// Start a dummy target server for the demo
	go func() {
		listener, err := net.Listen("tcp", targetAddr)
		if err != nil {
			log.Printf("Failed to start dummy target: %v", err)
			return
		}
		log.Printf("Dummy upstream server listening on %s", targetAddr)
		for {
			conn, err := listener.Accept()
			if err != nil {
				continue
			}
			go func(c net.Conn) {
				defer c.Close()
				io.Copy(c, c) // Echo server
			}(conn)
		}
	}()

	p := proxy.NewProxy(":8080", targetAddr)

	if err := p.Start(); err != nil {
		log.Fatal(err)
	}
}
