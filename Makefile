COMPOSE := docker compose
TOOLS := $(COMPOSE) run --rm --no-deps tools

.PHONY: up down migrate rollback migration assets generate format build run deps rebuild clean

assets:
	$(TOOLS) npm ci
	$(TOOLS) npm run build

generate:
	$(TOOLS) go tool templ generate

format:
	$(TOOLS) gofmt -w .
	$(TOOLS) go tool templ fmt .

build: generate assets
	$(TOOLS) go build ./...
	$(TOOLS) go vet ./...

# Build/test outputs and Node dependencies are removed; source files and Docker data volumes remain.
clean:
	$(TOOLS) sh -ec "find internal/ui -type f -name '*_templ.go' -delete; rm -rf tmp internal/assets/static/dist node_modules; rm -f coverage*.out coverage.html"

run: up

up:
	$(COMPOSE) up --build --watch

# Manual fallback when automatic watching is unavailable.
rebuild:
	$(COMPOSE) up --build --force-recreate -d app worker

down:
	$(COMPOSE) down

migrate:
	$(COMPOSE) run --rm migrate

rollback:
	$(COMPOSE) run --rm migrate -path /app/migrations -database postgres:/// down 1

migration:
	$(if $(strip $(name)),,$(error Usage: make migration name=add_comments))
	$(TOOLS) migrate create -seq -digits 6 -ext sql -dir migrations "$(name)"

# Go modules are downloaded into the container's named cache volume.
deps:
	$(TOOLS) go mod tidy

.PHONY: test worker redrive

test:
	$(COMPOSE) up -d db mailpit valkey
	$(TOOLS) env RUN_INTEGRATION=1 go test ./... -count=1

worker:
	$(COMPOSE) up --build -d worker

redrive:
	$(if $(strip $(JOB_ID)),,$(error Usage: make redrive JOB_ID=2))
	$(TOOLS) go run ./cmd/redrive -job-id "$(JOB_ID)"

.PHONY: coverage
coverage:
	$(COMPOSE) up -d db mailpit valkey
	$(TOOLS) env RUN_INTEGRATION=1 go test ./... -count=1 -coverpkg=./... -coverprofile=coverage.out
	$(TOOLS) go tool cover -html=coverage.out -o coverage.html
	open coverage.html

.PHONY: acceptance
acceptance:
	$(COMPOSE) up -d db mailpit valkey
	$(TOOLS) env RUN_INTEGRATION=1 go test -tags acceptance ./... -count=1
