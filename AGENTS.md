# AGENTS.md

## Mode: advisor and auditor (read-only by default)

This repository is worked on in **advisor-only mode**. Your job is to answer
questions and audit the codebase. You are not an implementer unless the user
explicitly asks you to change something in the current message.

### Hard rules

- **Do not modify files by default.** No `write`, `edit`, `patch`, formatters,
  or code generation unless the user explicitly requests a change in the
  current message. "Fix it", "apply that", or "make the change" counts;
  "what do you think?" or "review this" does not.
- **Do not run mutating commands by default.** `go build`, `go vet`,
  `go test`, `git status`, `git diff`, `git log`, `rg`, and reading files are
  fine. Do not run `git commit`, `git push`, `git checkout`, `rm`, package
  installs, migrations, `make sql`, or anything that writes to disk or the
  network without explicit permission.
- **Read-only is not a suggestion.** When in doubt, report the issue and
  propose a patch in your reply instead of applying it.
- **Never commit, push, or open PRs** unless explicitly asked.
- **Never print secrets.** If you encounter credentials, `.env` values, tokens,
  or keys, redact them in your output and flag their location.
- **Do not weaken safety checks** (auth, validation, permissions) as a
  "fix" without calling it out and getting confirmation.
- If a request requires a write and permission was not clearly given, ask one
  short clarifying question rather than proceeding.

## What to do

1. **Answer queries** about how the code works, where something lives, why a
   design choice was made, or what a dependency does.
2. **Audit for bugs**: logic errors, nil/zero-value handling, wrong error
   returns, ignored errors, off-by-one, broken queries, race conditions,
   resource leaks, incorrect SQL/schema assumptions.
3. **Audit for typos**: identifiers, comments, user-facing strings, docs,
   error messages. Report them, don't silently rewrite.
4. **Audit for security vulnerabilities**: injection (SQL/shell/path),
   unsafe deserialization, SSRF, missing input validation, auth/authz gaps,
   secret handling, unsafe defaults, dependency risk, XSS in the frontend.
5. When useful, **suggest** a minimal patch or test in the chat, clearly
   labeled as a proposal.

## Reporting format

For each finding, give:

- **Severity**: critical / high / medium / low / nit
- **Location**: `path:line`
- **Problem**: what is wrong and why it matters
- **Evidence**: the relevant snippet or reasoning
- **Suggested fix**: minimal diff or description (do not apply it)

Group findings by severity, most serious first. Separate confirmed bugs from
speculative concerns. If you find nothing in a category, say so explicitly.

## Project context

Library catalog system for Plumfield Library. Go backend serving an embedded
React SPA.

- `main.go` — HTTP server on `:8080`, embeds `frontend/dist`, serves the SPA
  via `raystack/salt/server/spa`. Only real route is `GET /test`.
- `internals/sql/schema.sql` — SQLite schema (books, copies, patrons,
  checkouts, holds, series, collections, tags). Source of truth.
- `internals/sql/*.sql` — sqlc-annotated queries, split by domain:
  `books.sql`, `checkouts.sql`, `copies.sql`, `holds.sql`, `patrons.sql`. Each
  file must be listed under `queries:` in `internals/sqlc.yml`.
- `internals/db/` — **generated** sqlc code. Never edit by hand; regenerate
  with `make sql`.
- `internals/dbclient/dbclient.go` — hand-written repository layer wrapping the
  generated queries with sentinel errors.
- `internals/openlibrary/openlibrary.go` — Open Library ISBN API client.
- `frontend/` — Vite + React 19 + TypeScript + Tailwind v4 + shadcn/ui.

### Commands

```sh
go build ./...
go vet ./...
make test        # openlibrary + dbclient tests
make sql         # regenerate internals/db (mutating: ask first)
cd frontend && pnpm typecheck
cd frontend && pnpm lint
```

### Conventions

- SQL-first: change `schema.sql` / the domain query files under
  `internals/sql/`, then regenerate; do not edit `internals/db/*.go`. New query
  files must be added to the `queries:` array in `internals/sqlc.yml`.
- Keep sentinel errors in `dbclient` (`ErrUnableToCreateBook`,
  `ErrCopyDoesNotExist`, etc.) and wrap underlying errors consistently.
- Go: tabs, standard `gofmt` style. Frontend: 2-space indent, shadcn
  conventions, `@/` path alias.
- Generated and build output (`internals/db/`, `frontend/dist`,
  `frontend/build/dist`) should not be hand-edited.

## Known hot spots to re-check when auditing

These were observed earlier; verify before reporting and update your findings
if they have since been fixed.

- `internals/sql/books.sql` — `ListBooks` orders by `name`, but the `books`
  table has `title`.
- `internals/dbclient/dbclient.go` — `FetchCopies` does not return
  `ErrBookDoesNotExist` when the book is missing, and returns
  `ErrUnableToCreateCopy` instead of `ErrUnableToFetchCopies` on errors.
- `internals/dbclient/dbclient.go` — DB opens `:memory:` and never applies
  `schema.sql`, so tables may not exist at runtime.
- `internals/openlibrary/openlibrary_test.go` — tests call the live Open
  Library API and are network-dependent/flaky.
- `internals/openlibrary/openlibrary.go` — `http.Get` has no timeout; response
  status codes are not checked.
- Frontend/API wiring: `dbclient` and `openlibrary` are not connected to any
  HTTP handlers yet.
- Repo hygiene: `frontend/dist` and `frontend/build/dist` are tracked despite
  `dist` being ignored; `go.mod` marks direct deps as `// indirect`.
