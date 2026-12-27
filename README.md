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

## Quick start

1. Create the application configuration:

   ```bash
   cp config.test.json config.json
   ```

   Update `config.json` for your library. The configuration schema is available in `config.schema.json`.

   | Field                    | Description                                                                     |
   | ------------------------ | ------------------------------------------------------------------------------- |
   | `library_name`           | Display name for the library                                                    |
   | `library_email`          | Sender address used for magic-link email                                        |
   | `session_cookie_domain`  | Domain for the session cookie                                                   |
   | `session_cookie_name`    | Session cookie name                                                             |
   | `magic_link_cookie_name` | Magic-link cookie name                                                          |
   | `hold_duration`          | Hold lifetime in days                                                           |
   | `dev`                    | Use a local Turso dev server (`http://localhost:8081`) and seed data on startup |

2. Create `.env` from the required secrets:

   ```dotenv
   TURSO_URL=lib://your-database.turso.io
   TURSO_TOKEN=your-turso-token
   JWT_TOKEN=a-long-random-signing-secret
   GMAIL_PASSWORD=your-gmail-app-password
   ```

   `.env` is intentionally ignored by Git. In local dev mode (`"dev": true`), the server connects to `http://localhost:8081` and uses a local token, so `TURSO_URL` and `TURSO_TOKEN` do not need to point to Turso Cloud.

3. Install frontend dependencies and build the applications:

   ```bash
   cd frontend && pnpm install
   cd ../admin && pnpm install
   cd ..
   make build
   ```

   `make build` builds the patron frontend and generates Go and frontend types before compiling the server.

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

## Common commands

| Command             | Purpose                                              |
| ------------------- | ---------------------------------------------------- |
| `make build`        | Build the frontend and Go server                     |
| `make dev`          | Start a local Turso dev server and run the Go server |
| `make vite`         | Run the patron frontend in development mode          |
| `make typegen`      | Generate TypeScript/Zod types from Go types          |
| `make test-db`      | Start Turso locally and run database tests           |
| `go run ./cmd/seed` | Import sample data into the configured database      |

## Configuration notes

- `config.json` is required by the server and is ignored by Git.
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
