# Repository Guidelines

## Project Structure & Module Organization

- `spec/` holds the product and architecture specifications in Markdown (`spec.md`, `spec_compact.md`).
- There is no application source tree yet; this repo is documentation-first.
- When adding implementation later, keep specs in `spec/` and place code in a top-level language folder (for example `go/` or `src/`) to keep documentation and code clearly separated.

## Build, Test, and Development Commands

- No build or test commands are defined yet.
- When introducing runnable code, add a `Makefile` or documented command list in this file and keep examples short (for example `make test`, `go test ./...`).

## Coding Style & Naming Conventions

- Documentation uses Markdown; keep headings in Title Case and keep lines reasonably short for readability.
- Prefer ASCII in docs unless a non-ASCII term is essential (some Russian terminology is already present in `spec/`).
- If code is added, document indentation, linting, and formatting tools here (for example `gofmt` for Go).

## Testing Guidelines

- No test framework is configured.
- When tests are introduced, specify where they live (for example `go/...` or `tests/`) and how to run them (for example `go test ./...`).

## Commit & Pull Request Guidelines

- This repository is not a Git checkout in the current workspace, so there is no local commit history to infer conventions from.
- Use clear, imperative commit messages (for example `Add memory engine spec outline`).
- Pull requests should include a short summary, rationale for changes, and links to any related issues or design discussions.

## Architecture & Documentation Notes

- This repo currently focuses on the ReasoningBank architecture and concepts.
- Keep new docs scoped: explain *what* changed and *why*, and link to the relevant section in `spec/spec.md` or `spec/spec_compact.md`.
