FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY ledger/go.mod ledger/go.sum ./

RUN GOWORK=off go mod download

COPY ledger/ ./

RUN CGO_ENABLED=0 GOWORK=off go build \
    -ldflags="-s -w" \
    -o /out/ledger ./cmd/ledger

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/ledger ./ledger

ENTRYPOINT ["./ledger"]
