.PHONY: api
SCHEMA_SRC := internals/sql/schema.erd.sql
SCHEMA_OUT := internals/sql/schema.sql

schema:
	perl -pe 's/(?<!NOT)(?<!DEFAULT) NULL\b//g' $(SCHEMA_SRC) > $(SCHEMA_OUT)
build:
	cd frontend && pnpm build
	go generate ./...
	go build
vite:
	cd frontend/ && pnpm dev
story:
	cd frontend/ && pnpm storybook
serve:
	set -a; source .env; set +a && go run main.go
preview:
	set -a; source .env; set +a && ./orchard

typegen:
	tygo generate
	cd frontend && pnpm exec ts-to-zod --all
count:
	tokei
test-db:
	@echo "Starting turso dev..."
	@turso dev --port 8080 > /dev/null 2>&1 & \
	SERVER_PID=$$!; \
	trap "kill $$SERVER_PID 2>/dev/null || true" EXIT; \
	until nc -z localhost 8080 2>/dev/null; do sleep 0.2; done; \
	cd internals/db && go test . --cover
