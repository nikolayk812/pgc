# Developing sqlc

## Building

For local development, install `sqlc` under an alias. We suggest `sqlc-dev`.

```
go build -o ~/go/bin/sqlc-dev ./cmd/sqlc
```

## Running Tests

The tests need PostgreSQL (set `POSTGRESQL_SERVER_URI`) or Docker.

```
go test ./...
```

To run the tests in the examples folder, which is a module of its own, use the `examples` tag from inside it.

```
cd examples && go test --tags=examples ./...
```

These tests need PostgreSQL or Docker too. To run the database yourself, use
[Docker Compose](https://docs.docker.com/compose/).

```
docker compose up -d
```

The tests use the following environment variables to connect to the
database. If `POSTGRESQL_SERVER_URI` is not set, they start PostgreSQL in Docker.

### For PostgreSQL

```
Variable               Value for Docker Compose
-----------------------------------------------
POSTGRESQL_SERVER_URI  postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable
```

### For MySQL

```
Variable     Default Value
-------------------------
MYSQL_HOST      127.0.0.1
MYSQL_PORT      3306
MYSQL_USER      root
MYSQL_ROOT_PASSWORD  mysecretpassword
MYSQL_DATABASE  dinotest
```
