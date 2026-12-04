# Changelog

All notable changes to this project are listed here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.1] - 2026-12-04

The `v1.0.0` tag points at a commit that does not contain the `cmd/xcli` entrypoints. Use `v1.0.1` or later.

### Fixed
- The `cmd/xcli` and `cmd/xcli-mcp` entrypoints were missing from the repository because of an unanchored `.gitignore` rule. `go install github.com/BKproduct/extrovert-cli/cmd/xcli@latest` now works.
- `make build` and `make install` used the old binary names.

### Added
- GitHub Actions workflow: build, vet and test on every push to `main` and every pull request.

## [1.0.0] - 2026-06-25

### Added
- Command-line access to the Extrovert API operations, including the `client` command group.
- Four bulk commands: `campaign-status`, `prospect-list-import`, `prospects-batch-find` and `campaign-clone`.
- JSON output and agent-friendly mode.
- Agent skill file (`SKILL.md`).
