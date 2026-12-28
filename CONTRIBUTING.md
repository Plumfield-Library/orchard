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
- Docker, if you need to build or test the container image
- Fly CLI (`flyctl`), if you are working on deployment configuration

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
```

If your change affects the container build or deployment setup, also validate:

```bash
make build    # docker build -t orchard .
```

For Fly-related changes, verify the configuration still matches the app's runtime expectations (`fly.toml`, Dockerfile, exposed port, required secrets, and `config.json` handling).

Database tests require a local Turso development server; `make test-db` starts and stops it automatically.

## Pull requests

- Complete the pull request template.
- Explain the problem, the implementation, and any user-visible behavior change.
- Include screenshots or recordings for UI changes.
- Link related issues using `Fixes #123` when appropriate.
- Ensure generated files are included when a change affects generated types or schemas.
- If you change Docker or Fly deployment behavior, document any new required secrets, config expectations, or operational steps in the PR and in `README.md`.

## Reporting issues

Use the bug report template for reproducible defects and the feature request template for new functionality. Include enough environment and reproduction details for maintainers to investigate.

## AI-assisted contributions

AI tools are welcome. If you submit it, you are responsible for it.

- A human must review, understand and test every change before
  opening a PR. No unattended agent PRs.
- By contributing, you confirm that you have the right to submit
  the work under this project's license, to the extent it is
  copyrightable, and that you know of no third-party code in it
  under incompatible terms.
- If a tool generated a substantial part of the change, say so in
  the PR description.

## License

By contributing, you agree that your contributions will be licensed under the [GNU Affero General Public License v3.0](LICENSE).
