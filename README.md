# PQC-Gateway (Quantum-Safe Proxy)

**PQC-Gateway** is a lightweight, hybrid post-quantum cryptographic proxy designed to secure TCP communications against both classical and future quantum threats. It establishes a secure channel using a hybrid key exchange mechanism combining **X25519** (Standard Elliptic Curve) and **ML-KEM-768 (Kyber)** (Post-Quantum Key Encapsulation).

![Status](https://img.shields.io/badge/Security-Quantum--Ready-blueviolet)

## 🚀 Features

*   **Hybrid Key Exchange**: Combines the speed of X25519 with the quantum resistance of Kyber-768 (ML-KEM via `liboqs`), ensuring robust security.
*   **Authenticated Encryption**: Secures data in transit using ChaCha20-Poly1305 with keys derived from the hybrid exchange.
*   **Transparent Proxying**: Middleware TCP proxy that easily integrates into existing architectures.
*   **Zero-Dependency Deployment (Docker)**: Multi-stage Docker build handles the complex C libraries (`liboqs`) for you.

---

## 🛠️ Prerequisites

To run this locally without Docker, you must have the following installed:
*   **Go** (1.23+)
*   **liboqs** (Open Quantum Safe C library) installed on your system.
*   **Tcpdump** (optional, for verifying encryption).

**Recommended:** Use **Docker** to avoid manually installing C libraries.

---

## 📦 Installation & Usage

### Option A: Using Docker (Recommended)

The Docker image comes pre-packaged with `liboqs`, the gateway server, and the test client.

1.  **Build the Image**:
    ```bash
    docker build -t pqc-gateway .
    ```

2.  **Run the Gateway**:
    ```bash
    # Runs the gateway on port 8080
    docker run -d --name pqc-gateway -p 8080:8080 pqc-gateway
    ```

### Option B: Running Locally

If you have `liboqs` installed on your host:

1.  **Clone the repo**:
    ```bash
    git clone https://github.com/SoulDragonTechnologies/PQC-Gateway.git
    cd PQC-Gateway
    go mod tidy
    ```

2.  **Start the Gateway (Server)**:
    ```bash
    go run cmd/main.go
    ```
    *Listens on `localhost:8080` and proxies to an internal dummy echo server at `localhost:8081`.*

3.  **Run the Client**:
    ```bash
    go run cmd/client/main.go
    ```
    *Connects to the gateway, performs the PQC handshake, and exchanges an encrypted message.*

---

## 🔍 Verifying Encryption

You can verify that your traffic is quantum-safe and encrypted by inspecting the network packets.

### 1. Using the Test Script
We provide a script that captures traffic during a test run and scans for plaintext leaks.

```bash
# Must be run with permissions to capture packets (root/sudo)
sudo ./scripts/verify_encryption.sh
```
**Expected Output:**
```text
✅ SUCCESS: Plaintext NOT found. Traffic is encrypted!
```

### 2. Viewing Packets Manually (tcpdump)
You can watch the encrypted traffic in real-time.

1.  **Start tcpdump** in a separate terminal:
    ```bash
    # Capture loopback traffic on port 8080
    sudo tcpdump -i lo port 8080 -X
    ```
2.  **Run the Client**:
    ```bash
    go run cmd/client/main.go
    ```
3.  **Observe**: You will see the handshake exchange followed by the data stream. The data payload will appear as randomized/garbled hex data, confirming that the plaintext "Hello Quantum World" is **not** visible on the wire.

---

## 📂 Project Structure

*   `cmd/main.go`: Entry point for the Gateway Server.
*   `cmd/client/main.go`: Entry point for the Test Client.
*   `pkg/crypto/mlkem.go`: Go bindings for the `liboqs` C library (Kyber-768).
*   `pkg/crypto/hybrid.go`: Logic for combining ECDH and PQC secrets safely.
*   `pkg/proxy/`: Core proxy logic and handshake state machine.
*   `scripts/verify_encryption.sh`: Automated verification tool.

## 📄 License
MIT
