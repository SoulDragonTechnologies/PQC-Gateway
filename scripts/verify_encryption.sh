#!/bin/bash
# Author: Pomaika'i L. Pai
set -e


# This script runs inside the container to verify encryption

echo "--- INSTALLING TCPDUMP ---"
apk add --no-cache tcpdump > /dev/null 2>&1

echo "--- STARTING PACKET CAPTURE ---"
# Capture traffic on the loopback interface (since client and server are both local)
# We capture traffic on port 8080 (the encrypted proxy port)
tcpdump -i lo port 8080 -w /tmp/capture.pcap &
TCPDUMP_PID=$!

sleep 2

echo "--- RUNNING PQC CLIENT ---"
# Run the client to generate traffic
pqc-client

sleep 1

# Stop local capture
kill $TCPDUMP_PID
sleep 1

echo ""
echo "--- ANALYZING TRAFFIC ---"
echo "Searching for plaintext 'Hello Quantum World' in the captured network packets..."

# We use grep on the binary pcap file.
# If encryption is working, grep should NOT find the string data in packet payloads.
# Note: tcpdump saves headers too, so we are just scanning the whole file.

if grep -a "Hello Quantum World" /tmp/capture.pcap; then
    echo "❌ FAILURE: Plaintext found in network traffic! ENCRYPTION IS BROKEN."
else
    echo "✅ SUCCESS: Plaintext NOT found. Traffic is encrypted!"
fi

echo ""
echo "--- RAW PACKET SAMPLE (First 5 packets) ---"
tcpdump -r /tmp/capture.pcap -X -c 5
