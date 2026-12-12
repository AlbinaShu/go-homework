FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOWORK=off go build -ldflags="-s -w" -o /out/auth ./cmd/auth

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/auth /app/auth

EXPOSE 50052

ENTRYPOINT ["/app/auth"]
