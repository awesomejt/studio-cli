# studio-cli

The **unified** `studio` command-line client for the Creator Studio family — one binary,
one config, one muscle memory across all three apps. Successor to the monorepo's `cman`.

```
studio course   import|export|sync|list|get|todo|bulk ...
studio playlist list|get|items|reorder|sync|todo|import|export ...
studio video    list|get|add|status|assets|sync|todo|import|export ...
studio init | studio config | studio version
```

The CLI is a *client*: it depends only on the three published API contracts, never on app
internals — so it doesn't re-couple the apps (refactor RECOMMENDATIONS.md §2). It owns
the local-filesystem side: root-path resolution, folder scaffolding with numbered
prefixes, `project.yaml` context detection, and CSV/YAML/JSON shaping.

| | |
|---|---|
| Status | Complete through Phase 4 (video, playlist, course commands, sync, init, Todoist passthroughs, goreleaser, shell completions); v1.0.0 gated on monorepo cutover |
| Stack | Go 1.27, Cobra |
| Depends on | studio-courses/playlists/videos API contracts (OpenAPI) |
| Binary | `studio` (config `~/.config/studio/config.yaml`, per-folder `project.yaml`) |

## Documents

* [REQUIREMENTS.md](REQUIREMENTS.md) — what it must do
* [TECH-SPEC.md](TECH-SPEC.md) — package layout, config, command tree
* [AGENTS.md](AGENTS.md) — workflow instructions for coding agents
* [TODO.md](TODO.md) — phased backlog
* [MEMORY.md](MEMORY.md) — seeded decisions and context
* [project.yaml](project.yaml) — machine-readable project metadata

## Origin

Ports the monorepo `cli-tool`'s plumbing (config, API client, CSV/YAML codecs, scaffold
engine, bulk machinery, project context) into `internal/` packages, then rebuilds the
command surface per domain against the new typed APIs.
