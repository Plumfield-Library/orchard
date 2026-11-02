sql:
	cd internals/ && /opt/homebrew/bin/sqlc generate
test:
	cd internals/openlibrary && go test --cover
	cd internals/dbclient && go test --cover
build:
	cd frontend && pnpm build
	go build
