# Orchard

Orchard is a lightweight, self-hostable library management system for small lending libraries. It combines a shared, title-first catalog with individual copy tracking and tools for patrons and staff across multiple branches.

Built with Go and SQLite-compatible Turso storage, Orchard is in active development for cataloging, browsing, circulation, holds, and branch-level library operations.

## Features

- Title-first catalog with authors, descriptions, reviews, collections, series, and tags
- Tracking for individual copies, barcodes, formats, call numbers, locations, and inventory status
- Patron-facing catalog browsing and full-text search
- Collection and tag filtering
- Patron authentication with email magic links
- Holds with configurable expiration
- Multi-branch and multi-collection data model
- MCP endpoint for tool-compatible integrations
- Separate React/TypeScript applications for the patron catalog and staff administration

## Technology

- **Backend:** Go, Chi, Bun, Turso serverless SQLite
- **Patron frontend:** React 19, TypeScript, Vite, TanStack Router/Query, shadcn/ui
- **Admin frontend:** React 19, TypeScript, Vite, TanStack Router, shadcn/ui
- **Authentication:** JWT and email magic links
- **Search:** SQLite full-text search

## Repository layout

```text
main.go                 Go server entry point
internals/api/          API resources and MCP handler
internals/auth/         Magic-link and session authentication
internals/constants/    Application configuration and secrets
internals/db/           Database models, queries, FTS, indexes, and seed data
internals/openlibrary/  Open Library integration
frontend/               Patron catalog application
admin/                  Staff administration application
cmd/seed/               Development and sample-data seed command
cmd/gen/                Code generation utility
config.test.json        Example application configuration
config.schema.json      Generated configuration schema
Makefile                Common build and development commands
```

## Prerequisites

- Go 1.26.11 or newer
- Node.js and pnpm
- Turso CLI (for local development and database tests)
- A Turso database and database token for non-dev environments
- Gmail SMTP credentials if magic-link email delivery is enabled
- Docker (for container builds and local container preview)
- Fly CLI (`flyctl`) if deploying to Fly.io

## Quick start

1. Create the application configuration:

   ```bash
   cp config.test.json config.json
   ```

   Update `config.json` for your library. The configuration schema is available in `config.schema.json`.

   | Field                    | Description                                                                                         |
   | ------------------------ | --------------------------------------------------------------------------------------------------- |
   | `$schema`                | Optional path to the JSON schema file (for editor validation)                                       |
   | `library_name`           | Display name for the library                                                                        |
   | `library_email`          | Sender address used for magic-link email                                                            |
   | `session_cookie_domain`  | Domain to set on the session cookie                                                                 |
   | `session_cookie_name`    | Session cookie name (default: `orchard-session`)                                                    |
   | `magic_link_cookie_name` | Magic-link cookie name (default: `orchard-magic-link`)                                              |
   | `hold_duration`          | Hold lifetime in days                                                                               |
   | `magic_link_exp_time`    | Magic-link token expiration time in minutes                                                         |
   | `session_exp_time`       | Login session expiration time in days                                                               |
   | `token_issuer`           | JWT issuer claim (default: `orchard-library-catalog-server`)                                        |
   | `session_audience`       | JWT audience claim for session tokens (default: `orchard-library-catalog`)                           |
   | `magic_link_audience`    | JWT audience claim for magic-link tokens (default: `orchard-magic-link`)                            |
   | `dev`                    | Use a local Turso dev server (`http://localhost:8081`) and seed data on startup                     |

2. Create `.env` from the required secrets:

   ```dotenv
   TURSO_URL=lib://your-database.turso.io
   TURSO_TOKEN=your-turso-token
   JWT_TOKEN=a-long-random-signing-secret
   GMAIL_PASSWORD=your-gmail-app-password
   ```

   `.env` is intentionally ignored by Git. `make dev` loads it with `set -a; source .env; set +a`, so `.env` should be shell-compatible (quote values when needed). For Docker `--env-file` and Fly secrets, use plain unquoted `KEY=value` entries (for example `.env.docker`, which `make preview` uses). In local dev mode (`"dev": true`), the server connects to `http://localhost:8081` and uses a local token, so `TURSO_URL` and `TURSO_TOKEN` do not need to point to Turso Cloud.

3. Install frontend dependencies:

   ```bash
   cd frontend && pnpm install
   cd ../admin && pnpm install
   cd ..
   ```

   For local development you can run the Go server directly (see below). For a production-style build, use the Docker image build described in [Docker](#docker).

4. Start the backend:

   ```bash
   make dev
   ```

   This starts a local Turso dev server on port `8081`, waits for it to be ready, then runs the Go server on `http://localhost:8080`. In dev mode, the server uses the local Turso instance and seeds sample data on startup. The server embeds the built patron frontend and exposes the API, authentication routes, and MCP endpoint on the same server.

5. Optionally seed the configured database with sample library data:

   ```bash
   go run ./cmd/seed
   ```

   The seed command is idempotent; existing rows are left unchanged. You usually do not need to run it manually when `dev` is enabled, because startup seeding runs automatically.

## Development

Run the patron frontend with Vite:

```bash
make vite
```

The Vite development server uses port `5173`. The Go server must still be running on port `8080`.

Run the separate admin frontend from its directory:

```bash
cd admin
pnpm dev
```

Run database tests with a local Turso development server:

```bash
make test-db
```

This command requires the Turso CLI and `nc`.

## Docker

The included `Dockerfile` builds the full application in a container:

- installs frontend dependencies for `frontend/` and `admin/`
- runs `go generate ./...` to build the frontend assets
- compiles the Go server
- copies `config.json` into the runtime image

Build the image locally:

```bash
make build
```

This runs `docker build -t orchard .`.

To run the container locally, provide runtime secrets with an env file (for example `.env.docker`) and start it with:

```bash
make preview
```

`make preview` runs `docker run --env-file .env.docker orchard`.

Notes:

- `config.json` must exist at Docker build time because it is copied into the image.
- Runtime secrets (`TURSO_URL`, `TURSO_TOKEN`, `JWT_TOKEN`, `GMAIL_PASSWORD`) are supplied via environment variables, not baked into the image.
- `.env.docker` should use unquoted `KEY=value` entries (same values as `.env`, but without shell quotes). This format also matches what `fly secrets set KEY=value` expects.
- The container listens on port `8080`.

## Fly.io

The repository includes a `fly.toml` configured for the `orchard` app with the Dockerfile builder.

Typical deployment flow:

1. Authenticate with Fly: `fly auth login`
2. Create/configure the app (first time only): `fly launch --no-deploy` or use the existing app name in `fly.toml`
3. Set runtime secrets:

   ```bash
   fly secrets set TURSO_URL=... TURSO_TOKEN=... JWT_TOKEN=... GMAIL_PASSWORD=...
   ```

4. Deploy:

   ```bash
   fly deploy
   ```

The current Fly configuration:

- builds from `Dockerfile`
- exposes the app internally on port `8080` with HTTPS forced
- keeps at least one machine running (`min_machines_running = 1`, `auto_stop_machines = "off"`)
- uses a shared 1 CPU / 256 MB VM by default

Before deploying, make sure the `config.json` you want baked into the image is present and correct for the target environment.

## Common commands

| Command             | Purpose                                              |
| ------------------- | ---------------------------------------------------- |
| `make dev`          | Start a local Turso dev server and run the Go server |
| `make vite`         | Run the patron frontend in development mode          |
| `make build`        | Build the Docker image (`orchard`)                   |
| `make preview`      | Run the Docker image locally using `.env.docker`     |
| `make typegen`      | Generate TypeScript/Zod types from Go types          |
| `make test-db`      | Start Turso locally and run database tests           |
| `go run ./cmd/seed` | Import sample data into the configured database      |

## Configuration notes

- `config.json` is required by the server and is ignored by Git.
- `config.json` is copied into the Docker image at build time; keep the target-environment config in place before building/deploying.
- `JWT_TOKEN` signs both magic-link and patron session tokens.
- `TURSO_URL` and `TURSO_TOKEN` configure the server's Turso Cloud database connection when `dev` is `false`.
- When `dev` is `true` (or the server is started with `-dev`), the server connects to a local Turso dev instance at `http://localhost:8081` and seeds sample data on startup.
- `GMAIL_PASSWORD` is used with SMTP for magic-link delivery.
- The server creates missing tables and initializes full-text search and indexes on startup.

## Development status

Orchard is actively under development. The core catalog, search, collections, tags, patrons, holds, and authentication data paths are implemented, while the staff administration interface and some circulation workflows continue to evolve.

## Contributing and license

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for development and pull request guidance.

Orchard is licensed under the [GNU Affero General Public License v3.0](LICENSE).

## AI

For this project I am using AI very lightly. I use it to write documentation, review changes, and troubleshoot bugs. But I personally write 99% of the code by hand. Contributions written with the help of AI are most welcome! Personally, I trust myself and my code more than I do LLMs. For more information, see [CONTRIBUTING.md](CONTRIBUTING.md#ai-assisted-contributions)
