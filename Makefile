.PHONY: dev stg prd build test sqlc seed

dev:
	@bash -c 'source scripts/env-dev.sh && go run ./cmd/api'

stg:
	@bash -c 'source scripts/env-stg.sh && go run ./cmd/api'

prd:
	@bash -c 'source scripts/env-prd.sh && go run ./cmd/api'

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

sqlc:
	sqlc generate

seed:
	@bash -c 'source scripts/env-dev.sh && go run ./cmd/seed'
