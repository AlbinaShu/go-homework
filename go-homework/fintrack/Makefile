-include .env
export

.DEFAULT_GOAL := build

.PHONY: build test migrate-up migrate-down compose-up compose-down logs proto

build:
	mkdir -p bin
	cd auth && GOWORK=off go build -o ../bin/auth ./cmd/auth
	cd ledger && GOWORK=off go build -o ../bin/ledger ./cmd/ledger
	cd gateway && GOWORK=off go build -o ../bin/gateway .

test:
	go test -race -count=1 ./ledger/... ./gateway/... ./auth/...

migrate-up:
	docker compose up -d --wait db
	goose -dir ledger/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	docker compose stop gateway ledger auth
	docker compose up -d --wait db
	goose -dir ledger/migrations postgres "$(DATABASE_URL)" down

compose-up: migrate-up
	docker compose up -d --build --wait

compose-down:
	docker compose down

logs:
	docker compose logs -f gateway ledger auth db redis

proto:
	protoc -I ./proto \
		--go_out=./ledger \
		--go_opt=paths=source_relative \
		--go-grpc_out=./ledger \
		--go-grpc_opt=paths=source_relative \
		proto/ledger/v1/ledger.proto
	protoc -I ./proto \
		--go_out=./gateway \
		--go_opt=paths=source_relative \
		--go_opt=Mledger/v1/ledger.proto=go-homework/fintrack/gateway/ledger/v1 \
		--go-grpc_out=./gateway \
		--go-grpc_opt=paths=source_relative \
		--go-grpc_opt=Mledger/v1/ledger.proto=go-homework/fintrack/gateway/ledger/v1 \
		proto/ledger/v1/ledger.proto

	protoc -I ./proto \
		--go_out=./auth \
		--go_opt=paths=source_relative \
		--go-grpc_out=./auth \
		--go-grpc_opt=paths=source_relative \
		proto/auth/v1/auth.proto
	protoc -I ./proto \
		--go_out=./gateway \
		--go_opt=paths=source_relative \
		--go_opt=Mauth/v1/auth.proto=go-homework/fintrack/gateway/auth/v1 \
		--go-grpc_out=./gateway \
		--go-grpc_opt=paths=source_relative \
		--go-grpc_opt=Mauth/v1/auth.proto=go-homework/fintrack/gateway/auth/v1 \
		proto/auth/v1/auth.proto

.PHONY: coverage
coverage:
	go test -race -count=1 -covermode=atomic -coverprofile=cover.out ./auth/... ./ledger/... ./gateway/...
	go tool cover -func=cover.out

.PHONY: public public-url public-stop

public: compose-up
	docker compose --profile public up -d tunnel
	docker compose logs --tail=50 tunnel

public-url:
	docker compose logs --no-color tunnel | grep -oE 'https://[a-z0-9-]+\.trycloudflare\.com' | tail -n 1

public-stop:
	docker compose --profile public stop tunnel

.PHONY: tunnel-ssh

tunnel-ssh:
	ssh -p 443 -o StrictHostKeyChecking=accept-new -o ServerAliveInterval=30 -R0:localhost:8080 a.pinggy.io
