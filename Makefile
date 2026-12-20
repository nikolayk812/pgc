.PHONY: build build-endtoend test test-ci test-examples test-endtoend test-goldeneye start psql proto

build:
	go build ./...

install:
	go install ./...

test:
	go test ./...

test-managed:
	POSTGRESQL_SERVER_URI="postgres://postgres:mysecretpassword@localhost:5432/postgres" go test -v ./...

vet:
	go vet ./...
	cd ./examples && go vet --tags=examples ./...

test-examples:
	go test --tags=examples ./...
	cd ./examples && go test --tags=examples ./...

build-endtoend:
	cd ./internal/endtoend/testdata && go build ./...

test-ci: test-examples build-endtoend vet

sqlc-dev:
	go build -o ~/bin/sqlc-dev ./cmd/sqlc/

goldeneye:
	cd ./internal/goldeneye && go build -o ~/bin/goldeneye ./cmd/goldeneye

test-goldeneye:
	cd ./internal/goldeneye && go test ./...

sqlc-gen-json:
	go build -o ~/bin/sqlc-gen-json ./cmd/sqlc-gen-json

start:
	docker compose up -d

fmt:
	go fmt ./...

psql:
	PGPASSWORD=mysecretpassword psql --host=127.0.0.1 --port=5432 --username=postgres dinotest

proto:
	buf generate
