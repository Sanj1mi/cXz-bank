-include .env
export

COMPOSE = docker compose -p cxz-bank --env-file .env \
	-f docker/docker-compose.yaml -f docker/docker-compose.dev.yaml
GOOSE = go tool goose

export GOOSE_DRIVER = postgres
export GOOSE_MIGRATION_DIR = migrations
export GOOSE_DBSTRING = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@127.0.0.1:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: dev build test lint up down logs ps psql nuke \
	migr-create migr-up migr-down migr-status resend

dev: up
	go tool air -c .air.toml

build:
	go build -o bin/ ./cmd/...

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run

up:
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f --tail=100

ps:
	$(COMPOSE) ps

psql:
	$(COMPOSE) exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

migr-create:
	@name="$(name)"; [ -n "$$name" ] || read -p "Mirg name: " name; \
	[ -n "$$name" ] || { echo "empty input"; exit 1; }; \
	$(GOOSE) -s create "$$name" sql

migr-up:
	$(GOOSE) up

migr-down:
	$(GOOSE) down

migr-status:
	$(GOOSE) status

nuke:
	@read -p "Nuke all (x-x)? [y/N] " a; [ "$$a" = "y" ]
	$(COMPOSE) down -v --remove-orphans
	rm -rf tmp bin

resend:
	@email="$(email)"; [ -n "$$email" ] || read -p "Email: " email; \
	echo "UPDATE outbox o SET published_at = NULL FROM users u \
	WHERE u.email = :'email' AND u.status = 'pending_email' \
	AND o.topic = 'user.registered' AND o.payload->>'user_id' = u.id::text;" \
	| $(COMPOSE) exec -T postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB) -v email="$$email"
