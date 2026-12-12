-include .env
export

.DEFAULT_GOAL := build

.PHONY: build test migrate-up migrate-down compose-up compose-down logs proto

build:
	mkdir -p bin
	cd ledger && GOWORK=off go build -o ../bin/ledger ./cmd/ledger
	cd gateway && GOWORK=off go build -o ../bin/gateway .

test:
	go test -race -count=1 ./ledger/... ./gateway/...

migrate-up:
	docker compose up -d --wait db
	goose -dir ledger/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	docker compose stop gateway ledger
	docker compose up -d --wait db
	goose -dir ledger/migrations postgres "$(DATABASE_URL)" down

compose-up: migrate-up
	docker compose up -d --build --wait

compose-down:
	docker compose down

logs:
	docker compose logs -f gateway ledger db redis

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
		--go_opt=Mledger/v1/ledger.proto=go-homework/hw12/gateway/ledger/v1 \
		--go-grpc_out=./gateway \
		--go-grpc_opt=paths=source_relative \
		--go-grpc_opt=Mledger/v1/ledger.proto=go-homework/hw12/gateway/ledger/v1 \
		proto/ledger/v1/ledger.proto
