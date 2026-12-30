.PHONY: run test mockery bruno verify build sqlc migrate-new migrate

run:
	go run ./commands

test:
	go test ./...

mockery:
	mockery

bruno:
	@if which hexag >/dev/null 2>&1; then hexag bruno; else go run github.com/king-glitch/hexag/cmd/hexag bruno -api-md docs/API.md; fi

verify:
	@if which hexag >/dev/null 2>&1; then hexag verify; else go run github.com/king-glitch/hexag/cmd/hexag verify; fi

build:
	CGO_ENABLED=0 go build -o bin/api ./commands

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0 generate

migrate-new:
	@test -n "$(NAME)" || { echo "usage: make migrate-new NAME=add_something"; exit 1; }
	@file="migrations/$$(date -u +%Y%m%d%H%M%S)_$(NAME).up.sql"; touch "$$file" && echo "created $$file"

migrate:
	go run ./commands/migrate
