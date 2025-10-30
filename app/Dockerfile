FROM golang:1.23-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    libopenblas0 \
    libomp-17-runtime \
    curl \
    git \
    ca-certificates \
 && rm -rf /var/lib/apt/lists/*


WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/main ./

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /out/main /usr/local/bin/main
ENTRYPOINT ["/usr/local/bin/main"]
