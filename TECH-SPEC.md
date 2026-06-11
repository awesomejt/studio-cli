# studio-cli — Technical Specification

## Stack

Go (latest stable) · Cobra · Viper · single module `github.com/<owner>/studio-cli`.

## Repository layout

```
studio-cli/
  main.go
  commands/
    root.go                # global flags, config init, version
    initcmd.go  configcmd.go  todo.go        # context-aware cross-domain commands
    course/    list.go get.go add.go import.go export.go sync.go todo.go bulk.go init.go
    playlist/  list.go get.go add.go items.go reorder.go refresh.go import.go export.go sync.go todo.go init.go
    video/     list.go get.go add.go status.go assets.go import.go export.go sync.go todo.go init.go
  internal/
    config/      # ~/.config/studio/config.yaml load/save, org resolution precedence
    client/      # generic REST client: base URL per service, org header, error mapping
    services/    # typed wrappers: courses.go, playlists.go, videos.go (per openapi.json)
    project/     # project.yaml read/write/detect (type, id, organization)
    scaffold/    # folder creation engine: numbered prefixes, dry-run plan/apply
    formats/     # csv.go, yaml.go, json.go codecs + tree<->flat shaping per domain
    output/      # tables, --json, progress/report rendering
  testdata/      # vendored contract fixtures from the three app repos
  install.sh  .goreleaser.yaml  .github/workflows/ci.yaml
```

Porting map from monorepo `cli-tool/cmd`:

| cman file | destination |
|---|---|
| `client.go` | `internal/client` (+ per-service wrappers in `internal/services`) |
| `config.go`, `root.go` flags | `internal/config`, `commands/root.go` |
| `project_config.go` | `internal/project` (adds `type:` field) |
| `csv_utils.go`, `bulk_csv.go` | `internal/formats` |
| `sync.go` scaffolding walk | `internal/scaffold` (tree comes from one `/export` call, not client-side reassembly of a flat list) |
| `import.go` / `export.go` | per-domain commands + `internal/formats` shaping |
| `bulk.go` | `commands/course/bulk.go` (CSV → JSON bulk endpoints; row loops move server-side) |
| `todo.go` | `commands/todo.go` + per-domain `todo.go` |
| `organization.go` | `internal/config` |

## Configuration

```yaml
# ~/.config/studio/config.yaml
organization: default
apis:
  courses:   http://localhost:5001
  playlists: http://localhost:5002
  videos:    http://localhost:5003
roots:
  courses:   ~/Creator/courses
  playlists: ~/Creator/playlists
  videos:    ~/Creator/videos
export_format: yaml
```

```yaml
# project.yaml (in a working folder; written by import/init)
type: course            # course | playlist | video — new vs cman
id: 12
organization: default
```

Migration niceties: if `~/.cman.yaml` exists and the new config doesn't, `studio config
migrate` offers a translation.

## Key behaviors

- **Context dispatch:** `studio sync|export|todo` with no domain looks for `project.yaml`,
  reads `type`, and routes to the matching domain command. Explicit domain always wins.
- **Scaffold engine:** input is the API's tree export; plan→apply with `--dry-run`
  printing the plan (pattern from cman's dry-run). Never deletes; reports orphans.
- **Errors:** wrap transport errors as `courses API (http://localhost:5001) unreachable: ...`.
- **Contract safety:** `internal/services` types are hand-written from each app's
  `openapi.json`, validated by vendored fixture tests in `testdata/` (refreshed when an
  app bumps its contract).

## Testing & CI

- Unit tests per internal package (scaffold gets plan-golden tests; formats get
  round-trip tests with monorepo example.yaml as a fixture).
- Command tests against `httptest` stubs per service.
- CI: `go vet`, `golangci-lint`, `go test ./...`, goreleaser snapshot build.
- Releases: tag `vX.Y.Z` → goreleaser → GitHub Release binaries + `install.sh`.
