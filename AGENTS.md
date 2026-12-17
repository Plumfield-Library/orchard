# AGENTS.md

## Codebase Navigation Guide

### Project Structure

- **Go Backend (root, `internals/`, `cmd/`):**
  - `main.go`: Entry point for the backend server.
  - `internals/api/`: HTTP handlers and API resources.
  - `internals/db/`: Database models and logic.
  - `internals/auth/`, `internals/constants/`, `internals/openlibrary/`: Auth, constants, and integrations.
  - `cmd/`: Contains subcommands/utilities (e.g., `seed`).

- **Frontend Apps:**
  - `admin/` and `frontend/`: Separate React+TypeScript apps using Vite and shadcn/ui.
    - `src/`: Main source code (components, routes, lib, etc.).
    - `public/`: Static assets.
    - `package.json`, `vite.config.ts`, etc.: Project configs.
    - shadcn/ui is used for design in these two dirs.

- **Other Files:**
  - `Makefile`: Common build/test commands.
  - `go.mod`, `go.sum`: Go dependencies.
  - `biome.json`, `tygo.yaml`: Tooling/configuration.

### Navigation Tips

- **Finding Files:** Use glob patterns (e.g., `**/*.go`, `frontend/src/**/*.tsx`) or search for symbols with regex.
- **Reading/Editing:** Always use full project-relative paths (e.g., `orchard/internals/api/handlers.go`).
- **Validation:** Run tests or builds if available to confirm changes.
- **Style:** Follow existing code and directory conventions. Make minimal, focused edits.
- **Finding Usages:** Use grep. For example `grep -rn "\bSymbol\b" --include=*.go .` to find usages of a Go symbol.

If unsure, ask for clarification or explore related files for more context.
