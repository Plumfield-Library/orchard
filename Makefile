.PHONY: api
SCHEMA_SRC := internals/sql/schema.erd.sql
SCHEMA_OUT := internals/sql/schema.sql

schema:
	perl -pe 's/(?<!NOT)(?<!DEFAULT) NULL\b//g' $(SCHEMA_SRC) > $(SCHEMA_OUT)
build:
	cd frontend && pnpm build
	go build
vite:
	cd frontend/ && pnpm dev
story:
	cd frontend/ && pnpm storybook
serve:
	go run main.go

typegen:
	tygo generate
	cd frontend && pnpm exec ts-to-zod --all
count:
	cloc --exclude-dir=node_modules,dist .
