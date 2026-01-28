# Threat Model: PQC-Gateway

## 1. Scope
The PQC-Gateway is a security-enhancing proxy designed to protect internal networking traffic from future quantum computer attacks while maintaining compatibility with legacy systems.

## 2. Attacker Model
- **"Store Now, Decrypt Later" (SNDL):** Attackers intercepting encrypted classical traffic today to decrypt it once cryptographically relevant quantum computers (CRQCs) are available.
- **Man-in-the-Middle (MITM):** Actively intercepting and modifying handshake traffic.

## 3. Security Properties
- **Quantum-Safe Forward Secrecy:** Hybrid key exchange ensuring that even if RSA/ECDSA is broken, the session remains secure via ML-KEM.
- **Crypto-Agility:** Ability to swap algorithms (handled via `liboqs`).

## 4. Risks and Mitigations
| Risk | Mitigation |
| --- | --- |
| Classical Algorithm Compromised | Quantum algorithm protects the session. |
| Quantum Algorithm Compromised | Classical algorithm protects the session (Hybrid logic). |
| Proxy Memory Exhaustion | Fixed-size buffers and optimized session management. |
| Large Packet Fragmentation | TCP-level proxying avoids UDP-style fragmentation issues. |
