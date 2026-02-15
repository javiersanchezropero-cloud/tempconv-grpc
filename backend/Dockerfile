# ---------- Build stage ----------
FROM golang:1.25-alpine AS builder


WORKDIR /app

# Copiar go.mod y go.sum primero
COPY go.mod go.sum ./
RUN go mod download

# Copiar el resto del código
COPY . .

# Compilar binario
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

# ---------- Runtime stage ----------
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080
EXPOSE 9090

CMD ["./server"]
