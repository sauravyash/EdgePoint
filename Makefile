SHELL := /bin/sh

.PHONY: dev test test-integration lint seed format sqlc migrate

dev:
	docker compose --env-file .env.example up --build

test:
	go test ./...

test-integration:
	go test -tags=integration ./... -count=1

lint:
	go vet ./...

seed:
	go run ./cmd/seed

format:
	gofmt -w $$(find . -name '*.go' -not -path './internal/db/sqlcdb/*')

sqlc:
	sqlc generate

migrate:
	docker run --rm -v $$(pwd)/migrations:/migrations --network host migrate/migrate -path=/migrations -database "$${EDGEPOINT_DATABASE_URL}" up