# Contracts: Container 1.8 Command Mapping

**Feature**: specs/017-container-1-8-support/spec.md | **Date**: 2026-12-16
**Source of truth**: installed `container 1.8.0` `--help` output and live behavior (2026-12-16 on macOS 27.3, commit `762220b`) + https://github.com/apple/container/releases/tag/1.8.0. Installed-CLI help is authoritative where it conflicts with release-note wording.

Every state-changing action shows its exact command(s) in a preview and requires approval. Removals require type-to-confirm. Dry-run shows the commands without executing. Overwriting an existing export archive requires explicit preview confirmation.

## Container List (`container list`)

| Action | Command |
|---|---|
| List containers (default, unchanged) | `container list --all` |
| List with label filters | `container list --all --label <key> ...` (each criterion is `key` or `key=value`; repeat for AND) |
| Start / stop / delete / logs / shell / commit | Unchanged (`container start`, `container stop`, `container delete`, `container logs`, `container exec`, `container commit <id> <reference>`) |

- `--label` is new in 1.8.0 and is accepted in its short `-l` form too; actui uses the long form for previews.
- Validation: empty overall filter clears the filter; an empty individual key is rejected before execution; the first `=` splits key/value; values are passed verbatim (CLI matches literally).
- Refresh keeps active filters; actions target only the selected visible container.

## Container Export (`container commit` + `container image save`)

| Step | Command |
|---|---|
| Commit stopped container filesystem to a temporary image | `container commit <container-id> <generated-image-ref>` |
| Save temporary image as OCI archive | `container image save --output <archive-path> <generated-image-ref>` |
| Optional cleanup after successful save | `container image rm <generated-image-ref>` |

- The previous `container export --image <reference> <id>` mapping is REMOVED: 1.8.0 rejects it with `Error: Unknown option '--image'`.
- 1.8.0 `container export --output` replaces an existing file atomically and rejects an existing directory; `container image save --output` was live-verified to replace an existing file. actui therefore requires an explicit overwrite confirmation when the computed archive path exists and rejects an existing directory at the computed path before execution.
- Only stopped containers are exportable; the archive path is generated from the destination directory and current timestamp.

## Image List (`container image list`)

| Action | Command |
|---|---|
| List images | `container image list` (unchanged) |
| Pull / build / prune / inspect / delete | Unchanged |

- 1.8.0 behavior: unreadable images are omitted with a warning and the command still exits 0. actui treats this as a successful partial listing and surfaces the warning; non-zero exits keep the error path.

## Local Kubernetes Clusters (`container cluster`)

| Action | Command |
|---|---|
| List clusters | `container cluster list` / `container cluster list --nodes` |
| Create cluster | `container cluster create [--name <name>] [--cpus <n>] [--memory <size>] [--rm] [--node-image <ref>] [--workers <spec> ...] [--cni <path\|NONE>] [--shared-image-store]` |
| Delete cluster | `container cluster delete --name <name>` (type-to-confirm) |
| Write kubeconfig | `container cluster write-config --name <name> [--kubeconfig <path>]` |
| Legacy `container k8s` alias | REMOVED — `container k8s --help` returns `Error: unknown command 'k8s'` (exit 64) on 1.8.0; do not offer or document it as current syntax |

- 1.8.0 has no `cluster` CLI shape change relative to 1.7.1; kubeconfig writes are now owner-only upstream.
- Start and load-image remain absent (already removed in earlier releases).

## Unchanged surfaces

- Machines (`container machine create/set/list/inspect/logs/run/stop/delete/set-default`): no 1.8.0 shape change.
- Build (`container build`): syntax unchanged; `--debug`/builder debug is opt-in and not exposed by actui.
- Registries (`container registry ...`), daemon (`container system status/start/stop`), network and volume families: not changed for actui-owned flows; volume journaling/size defaults are out of scope because actui has no volume UI.

## Docs contract

- README states Apple Container 1.8.0 as the supported backend, macOS 27.x on Apple Silicon, the `f` label filter entry point and syntax, the export `commit` + `image save` behavior with overwrite confirmation, the image-list warning behavior, and the 1.8.0 security-fix rationale.
- `docs/user-guide.md`, `docs/ai-menu-map.md`, `docs/binary-build-automation.md`, `.github/agents/copilot-instructions.md`, and `tests/integration/documentation_test.go` are updated; no stale current user-facing `1.7.1`, `container export --image`, or `container k8s` references remain. Historical specs under `specs/` are excluded.
- `docs/user-guide.md` and `docs/ai-menu-map.md` name `container cluster` as the only 1.8.0 local-cluster family and record that `container k8s` is not valid.
- No constitution amendment is required: the platform target stays macOS 27.x on Apple Silicon and no new architectural principle is introduced.
