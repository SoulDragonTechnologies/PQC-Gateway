# PQC-Gateway

A high-performance **Post-Quantum Cryptography (PQC) Proxy** built with Go and `liboqs`. It acts as a "Quantum-Safe Tunnel," upgrading legacy TCP connections with a Hybrid Key Exchange (X25519 + ML-KEM-768) and ensuring secure traffic encryption before it reaches the destination.

![Status](https://img.shields.io/badge/Security-Quantum--Ready-blueviolet)

## Features

*   **Hybrid Key Exchange:** Combines **X25519** (classical ECDH) with **ML-KEM-768** (NIST-standard Kyber), ensuring security against both classical and future quantum attacks.
*   **Authenticated Encryption:** Secures the data tunnel using **ChaCha20-Poly1305** derived from the hybrid secret.
*   **Crypto-Agility:** Built on `liboqs` (Open Quantum Safe), allowing for easy algorithm rotation.
*   **Zero-Dependency Deployment:** Uses a multi-stage **Docker** build to compile C-based quantum libraries (`liboqs`) and link them into a static Go binary.

## Quick Start

### 1. Run the Gateway
The easiest way to run the system is via Docker. The image includes the gateway, a test client, and a dummy backend server.

```bash
# Build and run the container
docker build -t pqc-gateway .
docker run -d --name pqc-gateway -p 8080:8080 pqc-gateway
```

### 2. Verify the Quantum Tunnel
We have included a verification script that performs a handshake, sends encrypted data ("Hello Quantum World"), and uses `tcpdump` to prove that the traffic is encrypted on the wire.

```bash
docker exec -it pqc-gateway /app/scripts/verify_encryption.sh
```

**Expected Output:**
```text
✅ SUCCESS: Plaintext NOT found. Traffic is encrypted!
```

## Architecture

1.  **Handshake:** 
    *   Client sends X25519 public key + ML-KEM-768 public key.
    *   Server encapsulates a shared secret using ML-KEM and mixes it with the X25519 secret using **HKDF-SHA256**.
2.  **Tunnel:**
    *   Once the session key is established, all traffic is wrapped in a custom protocol: `[Length 4B] [Nonce 12B] [Ciphertext]`.
    *   Encryption is handled by **ChaCha20-Poly1305**.

## Project Structure

*   `cmd/`: Entry points for the Gateway and the Test Client.
*   `pkg/crypto/`: The core crypto logic.
    *   `mlkem.go`: CGO bindings for `liboqs`.
    *   `hybrid.go`: HKDF mixing logic.
*   `pkg/proxy/`: TCP proxying and Handshake state machine.
*   `scripts/`: Verification and certificate tools.

## Security

See [Threat Model](docs/threat_model.md) for a detailed analysis of the "Store Now, Decrypt Later" attack vector and our mitigations.

## License
MIT
