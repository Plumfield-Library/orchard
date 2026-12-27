.PHONY: api

build:
	cd frontend && pnpm build
	go generate ./...
	go build
vite:
	cd frontend/ && pnpm dev
story:
	cd frontend/ && pnpm storybook
dev:
	@echo "Starting turso dev..."
	@turso dev --port 8081 > /dev/null 2>&1 & \
	SERVER_PID=$$!; \
	trap "kill $$SERVER_PID 2>/dev/null || true" EXIT; \
	until nc -z localhost 8081 2>/dev/null; do sleep 0.2; done; \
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
