# Contributing to Orchard

Thank you for helping improve Orchard. Contributions of code, documentation, bug reports, and feature ideas are welcome.

## Before you start

- Search existing issues and pull requests before opening a new one.
- For substantial features or behavioral changes, open an issue first to discuss the proposed approach.
- Keep changes focused and avoid unrelated cleanup.
- Do not commit secrets, local configuration, database credentials, or generated personal data.

## Development setup

Prerequisites:

- Go 1.26.11 or newer
- Node.js and pnpm
- A Turso database and database token
- The Turso CLI and `nc` for database tests

Create local configuration by following the setup instructions in [README.md](README.md).

## Making changes

1. Create a branch from the current default branch.
2. Make the smallest coherent change that addresses the issue.
3. Follow the existing Go and TypeScript conventions.
4. Add or update focused tests for behavior changes.
5. Run the relevant validation before submitting.

Common validation commands:

```bash
go test ./...
make test-db
cd frontend && pnpm lint && pnpm typecheck
cd admin && pnpm lint && pnpm typecheck
make build
```

Database tests require a local Turso development server; `make test-db` starts and stops it automatically.

## Pull requests

- Complete the pull request template.
- Explain the problem, the implementation, and any user-visible behavior change.
- Include screenshots or recordings for UI changes.
- Link related issues using `Fixes #123` when appropriate.
- Ensure generated files are included when a change affects generated types or schemas.

## Reporting issues

Use the bug report template for reproducible defects and the feature request template for new functionality. Include enough environment and reproduction details for maintainers to investigate.

## License

By contributing, you agree that your contributions will be licensed under the [GNU Affero General Public License v3.0](LICENSE).
