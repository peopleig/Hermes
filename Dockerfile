FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /bin/producer ./cmd/producer
RUN go build -o /bin/worker ./cmd/worker

# Final stage — minimal image with just the binaries
FROM alpine:latest

COPY --from=builder /bin/producer /app/producer
COPY --from=builder /bin/worker /app/worker