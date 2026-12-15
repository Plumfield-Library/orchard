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
	cd frontend && pnpm exec ts-to-zod ../tmp/tygo/database.out.ts src/types/database.gen.ts --inferredTypes src/types/inferred.gen.ts
	cd frontend && pnpm exec ts-to-zod ../tmp/tygo/api.out.ts src/types/api.gen.ts --inferredTypes src/types/inferred-api.gen.ts
count:
	cloc --exclude-dir=node_modules,dist .
