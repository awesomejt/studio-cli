# AGENTS.md — studio-cli

Instructions for coding agents working in this repository.

## What this repo is

The unified `studio` Go CLI for the Creator Studio apps. A *client*: file-system
operations, format shaping, and ergonomics. See `MEMORY.md` for decisions,
`TECH-SPEC.md` for layout, `TODO.md` for backlog.

## Boundaries (do not violate)

- **API-only.** Never connect to a database; never embed app business logic. If a
  command needs server behavior that doesn't exist (validation, ordering, roll-ups),
  file it against the app repo — do not compute it client-side.
- Domain command packages (`commands/course`, `commands/playlist`, `commands/video`)
  stay isolated: they may import `internal/*`, never each other. This keeps a future
  split mechanical.
- `internal/services` types follow the apps' committed `openapi.json` files; drift is
  fixed by refreshing `testdata/` fixtures, not by loosening types.
- Scaffolding never deletes user files. Plan → apply, always dry-runnable.

## Commands

```bash
go build -o studio .
go test ./...
go vet ./... && golangci-lint run
goreleaser build --snapshot --clean        # release smoke test
```

## Hard rules

1. Every new command supports `--json` output and, if it writes files or bulk-mutates,
   `--dry-run`.
2. Org resolution precedence is fixed (`--organization-id` → `--organization-name` →
   `--organization` → config → `default`) — never reorder it.
3. `project.yaml` is the only local state besides the config file; no caches or lock
   files without a MEMORY.md decision.
4. Transport errors must name the service and configured URL.
5. New internal packages need unit tests; new commands need httptest-stub tests.
6. Keep `cman` parity commitments (aliases `task`/`tasks`, dry-run UX, csv templates in
   `examples/`) unless a MEMORY.md entry retires them.

## Session workflow

- Start: read `MEMORY.md` and `TODO.md`. End: update both; dated decisions with why.
- Commits: imperative subject, body explains why. CHANGELOG for user-visible changes.

## Definition of done

Build + tests + lint green, dry-run verified for new write paths, TODO/MEMORY/CHANGELOG
updated.
