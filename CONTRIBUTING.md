# Contributing

## Workflow
1. Fork the repository.
2. Create a feature branch from `main`.
3. Commit using conventional commit style (`feat:`, `fix:`, `docs:`, `chore:`).
4. Run `./scripts/lint` and `./scripts/test`.
5. Open a Pull Request with context, tests, and rollout notes.

## Development
- Go 1.22+
- Use `./scripts/bootstrap` to install tooling.
- Keep generated or formatted changes isolated in dedicated commits.

## Pull Request expectations
- Keep API changes backward compatible unless explicitly discussed.
- Add or update tests for behavioral changes.
- Update README/docs when public behavior changes.
