# Stage 1: Build liboqs
FROM alpine:latest AS liboqs-builder

RUN apk add --no-cache \
    build-base \
    cmake \
    git \
    ninja \
    openssl-dev \
    python3 \
    bash

WORKDIR /build
RUN git clone --depth 1 --branch main https://github.com/open-quantum-safe/liboqs.git
WORKDIR /build/liboqs
RUN mkdir build && cd build && \
    cmake -GNinja -DOQS_USE_OPENSSL=ON -DBUILD_SHARED_LIBS=ON -DCMAKE_INSTALL_PREFIX=/usr/local .. && \
    ninja install

# Stage 2: Build Go App
FROM golang:1.21-alpine AS app-builder

RUN apk add --no-cache build-base pkgconfig

# Copy liboqs from previous stage
COPY --from=liboqs-builder /usr/local/include /usr/local/include
COPY --from=liboqs-builder /usr/local/lib /usr/local/lib

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy

RUN CGO_CFLAGS="-I/usr/local/include" CGO_LDFLAGS="-L/usr/local/lib" go build -o pqc-gateway ./cmd/main.go
RUN CGO_CFLAGS="-I/usr/local/include" CGO_LDFLAGS="-L/usr/local/lib" go build -o pqc-client ./cmd/client/main.go

# Stage 3: Runtime
FROM alpine:latest
RUN apk add --no-cache openssl bash tcpdump

COPY --from=liboqs-builder /usr/local/lib /usr/local/lib
COPY --from=app-builder /app/pqc-gateway /usr/local/bin/pqc-gateway
COPY --from=app-builder /app/pqc-client /usr/local/bin/pqc-client
COPY scripts /app/scripts
RUN chmod +x /app/scripts/*.sh



ENV LD_LIBRARY_PATH=/usr/local/lib
ENTRYPOINT ["pqc-gateway"]
