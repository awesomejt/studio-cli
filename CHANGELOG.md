# Changelog

## Unreleased

- T2: added command-level tests for video, playlist, and course subcommands (22 tests).

## v0.1.0

- Phase 0–1: `studio video` subcommands (list, get, add, update, status, archive, delete, assets, todo, import, export).
- Phase 2: `studio playlist` subcommands (list, get, add, update, delete, archive, items, reorder, refresh, todo, import, export).
- Phase 3: `studio course` subcommands (list, get, add, update, delete, archive, progress, chapters, lessons, assets, todo, import, export).
- Phase 3+: `studio course sync` (scaffold chapter/lesson directories from API state); `studio playlist sync`; bulk course commands (copy-course, copy-chapter, update-lessons, move-lessons).
- Phase 4: goreleaser config (linux/amd64, linux/arm64, darwin/arm64); `install.sh` POSIX installer with sha256 verification; shell completions (bash/zsh/fish/powershell); `studio playlist init` and `studio course init` interactive commands.
