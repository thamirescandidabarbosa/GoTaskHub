# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o gotaskhub ./cmd/main.go

# Run stage
FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /app/gotaskhub /gotaskhub
EXPOSE 8080
ENTRYPOINT ["/gotaskhub"]
