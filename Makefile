.PHONY: api
sql:
	cd internals/ && /opt/homebrew/bin/sqlc generate
	cd genzod/ && go run . ../internals/db > ../frontend/src/dbtypes.ts
test:
	cd internals/openlibrary && go test --cover
	# TODO: Add client tests
	# cd internals/dbclient && go test --cover
build:
	cd frontend && pnpm build
	go build
api:
	go tool oapi-codegen --config=api.config.yaml openapi.yaml
