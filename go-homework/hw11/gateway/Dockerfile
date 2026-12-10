FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY ledger/go.mod ledger/go.sum ./ledger/
COPY gateway/go.mod gateway/go.sum ./gateway/

WORKDIR /src/gateway

RUN GOWORK=off go mod download

COPY ledger/ /src/ledger/
COPY gateway/ /src/gateway/

RUN CGO_ENABLED=0 GOWORK=off go build \
    -ldflags="-s -w" \
    -o /out/gateway .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/gateway ./gateway

EXPOSE 8080

ENTRYPOINT ["./gateway"]
