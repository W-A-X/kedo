# Contributing to kedo

Thanks for your interest in contributing! 🎉

## Getting started

1. Fork the repo and clone your fork.
2. Ensure Go 1.21+ is installed (`go version`).
3. Build & test locally:

   ```bash
   go build ./...
   go vet ./...
   go test ./...
   ```

## Workflow

- Create a feature branch from `main`: `git checkout -b feat/my-change`.
- Keep commits focused and use conventional prefixes: `feat:`, `fix:`, `chore:`, `docs:`, `test:`.
- Run `go fmt ./...` before committing.
- Open a PR against `main` with a clear description and, if applicable, test evidence.

## Code expectations

- Add/extend tests for new behavior (packages under `internal/`).
- Keep the curl-compatible CLI surface consistent; update README option table when adding flags.
- Avoid breaking existing flags/options without discussion.

## Reporting bugs

Use the bug report template and include: OS/arch, kedo version (`kedo -V`), command used, expected vs. actual output.
