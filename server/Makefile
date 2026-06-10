.PHONY: dev build test test-unit test-integration lint coverage-gate \
        migrate-up migrate-down generate logs agent-status swagger clean

APP_NAME := dentalos
DATABASE_URL ?= postgres://dentalos_user:dentalos_pass@localhost:5432/dentalos?sslmode=disable

# ── Development ──────────────────────────────────────────────────

dev:
	docker compose -f ../docker-compose.yml -f ../docker-compose.dev.yml up --build

dev-down:
	docker compose -f ../docker-compose.yml -f ../docker-compose.dev.yml down

dev-logs:
	docker compose -f ../docker-compose.yml -f ../docker-compose.dev.yml logs -f api agent-runner worker scheduler

# ── Build ────────────────────────────────────────────────────────

build:
	go build -ldflags="-w -s" ./cmd/...

build-all:
	go build -ldflags="-w -s" ./cmd/api
	go build -ldflags="-w -s" ./cmd/agent-runner
	go build -ldflags="-w -s" ./cmd/worker
	go build -ldflags="-w -s" ./cmd/scheduler

install:
	go mod download

# ── Testing ──────────────────────────────────────────────────────

test: test-unit test-integration

test-unit:
	go test ./internal/... -race -short -tags unit -count=1 -coverprofile=coverage.out -covermode=atomic

test-integration:
	go test ./tests/integration/... -race -tags integration -timeout 5m -count=1

test-race:
	go test ./... -race -count=1

test-cover-html: test-unit
	go tool cover -html=coverage.out -o coverage.html

# ── Linting ─────────────────────────────────────────────────────

lint:
	golangci-lint run ./... --timeout 5m

lint-fast:
	golangci-lint run ./... --fast --timeout 2m

# ── Coverage Gate ────────────────────────────────────────────────

coverage-gate:
	@go test ./internal/... -coverprofile=coverage.out -covermode=atomic -count=1
	@COVERAGE=$$(go tool cover -func=coverage.out | grep "^total" | awk '{print $$3}' | tr -d '%'); \
	echo "Total coverage: $$COVERAGE%"; \
	if [ "$$(echo "$$COVERAGE < 80" | bc)" = "1" ]; then \
		echo "❌ Coverage $$COVERAGE% < 80% — BUILD FAILED"; exit 1; \
	else \
		echo "✅ Coverage $$COVERAGE% >= 80% — PASSED"; \
	fi

# ── Migrations ──────────────────────────────────────────────────

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

migrate-force:
	@read -p "Version to force: " version; \
	migrate -path migrations -database "$(DATABASE_URL)" force $$version

# ── Code Generation ─────────────────────────────────────────────

generate:
	@echo "Code generation (sqlc, wire) will be set up in future sprints"
	# sqlc generate && wire ./...

# ── Docker ───────────────────────────────────────────────────────

docker-build:
	docker compose -f ../docker-compose.yml build

docker-push:
	@echo "Docker push configured for CI/CD pipeline"

logs:
	docker compose -f ../docker-compose.yml -f ../docker-compose.dev.yml logs -f api agent-runner worker scheduler

# ── Agent Operations ────────────────────────────────────────────

agent-status:
	@echo "Agent tasks in last 24h:"
	@psql "$(DATABASE_URL)" -c \
	  "SELECT agent_name, status, count(*) FROM agent_tasks \
	   WHERE created_at > NOW() - INTERVAL '24h' \
	   GROUP BY 1,2 ORDER BY 1,2;" 2>/dev/null || \
	  echo "⚠️  Could not connect to database. Is it running?"

# ── Utility ──────────────────────────────────────────────────────

clean:
	rm -rf bin/ dist/ coverage.out coverage.html
	go clean -cache -testcache

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

.PHONY: dev dev-down dev-logs build build-all install test test-unit \
        test-integration test-race test-cover-html lint lint-fast \
        coverage-gate migrate-up migrate-down migrate-create migrate-force \
        generate docker-build docker-push logs agent-status clean vet fmt tidy
