# Contributing

Thanks for helping. This is an unofficial provider, maintained in spare time.

1. Open an issue first for anything bigger than a small fix.
2. Fork, branch from `main`, and keep each pull request focused.
3. Install the git hooks once with `make hooks` (needs [pre-commit](https://pre-commit.com)). They check formatting, lint, secrets and commit messages. Add or update tests for your change.
4. Run `make generate` and commit the updated `docs/` if you change a schema.
5. Write commit messages as [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, `docs:`, `chore:`).
6. Use synthetic data only: no real tenant URLs, IDs, table names or tokens.

See [DEVELOPMENT.md](DEVELOPMENT.md) for local setup. By contributing you agree
that your work is released under the [MPL-2.0](LICENSE) license.
