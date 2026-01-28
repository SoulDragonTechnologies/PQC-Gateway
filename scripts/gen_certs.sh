#!/bin/bash

# Script to generate legacy certificates for testing
# PQC certs would require specialized tools (like oqs-openssl)

set -e

DIR="certs"
mkdir -p $DIR

echo "Generating legacy CA..."
openssl genrsa -out $DIR/ca.key 4096
openssl req -x509 -new -nodes -key $DIR/ca.key -sha256 -days 1024 -out $DIR/ca.crt -subj "/CN=PQC-Gateway-CA"

echo "Generating server key and CSR..."
openssl genrsa -out $DIR/server.key 2048
openssl req -new -key $DIR/server.key -out $DIR/server.csr -subj "/CN=localhost"

echo "Signing server certificate..."
openssl x509 -req -in $DIR/server.csr -CA $DIR/ca.crt -CAkey $DIR/ca.key -CAcreateserial -out $DIR/server.crt -days 500 -sha256

echo "Done! Certificates generated in $DIR"
