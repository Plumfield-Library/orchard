.PHONY: api

build:
	docker build -t orchard .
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
	@echo "Starting turso dev..."
	@turso dev --port 8081 > /dev/null 2>&1 & \
	SERVER_PID=$$!; \
	trap "kill $$SERVER_PID 2>/dev/null || true" EXIT; \
	until nc -z localhost 8081 2>/dev/null; do sleep 0.2; done; \
	set -a; source .env; set +a; TURSO_URL=http://127.0.0.1:8081 go run ./cmd/seed; \
	docker run -p 127.0.0.1:8080:8080 --add-host=host.docker.internal:host-gateway --env-file .env.docker orchard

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
