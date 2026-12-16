# Quickstart: Validate Container 1.8 Support

**Feature**: specs/017-container-1-8-support/spec.md | **Date**: 2026-12-16

## Prerequisites

- macOS 27.x on Apple Silicon with Apple Container 1.8.0: `container --version` shows `1.8.0`; `container system status` is running.
- Build actui: `go mod download && go build -o actui ./cmd/actui`.
- At least one container with labels for the filter scenarios. The builder container carries `com.apple.container.plugin=builder` and `com.apple.container.resource.role=builder`; `buildkit` is a convenient fixture.
- A small stopped container for the export scenario.

## Validation scenarios

1. **Label filter composition and behavior**
   - Open `./actui`, press `f`, enter `com.apple.container.plugin` and press `enter`. Expect only containers carrying that label; compare with `container list --all --label com.apple.container.plugin`.
   - Repeat with `com.apple.container.plugin=builder`, then with both `com.apple.container.plugin=builder com.apple.container.resource.role=builder`. Compare each result with the equivalent repeated `--label` invocation; multiple criteria must AND.
   - Press `r` with a filter active; the filter must remain applied. Press `f`, clear the field, press `enter`; the full list must return.
   - Enter a filter that matches nothing; expect a readable filter-specific empty state and a clear route back. Enter `=value` or an empty key; expect a readable validation message with no command executed.
   - Type a label containing `q` (for example `queue`) in the filter field; the app must not quit. Press `esc` while editing; edits are discarded and the applied filter remains.

2. **Export a stopped container**
   - Select a stopped container, open the submenu, choose Export, and enter a writable destination directory.
   - Expect a two-command preview: `container commit <id> <generated-ref>` then `container image save --output <archive> <generated-ref>`. The old `container export --image` form must not appear.
   - Approve with `y`; expect a success result, the archive in the destination, and the optional cleanup prompt for the temporary image.
   - Run the same export twice into the same destination at the same generated timestamp only if you can force a name collision; otherwise create a file at the computed archive path (or use the unit test fixture). Expect the preview to identify the overwrite explicitly and require confirmation. Cancel and confirm the existing file is untouched.
   - Put a directory at the computed archive path; expect a readable pre-execution error.
   - Repeat with `./actui --dry-run`; expect the same previews and no files or images changed.
   - Confirm a running container still does not offer Export.

3. **Image list warning behavior**
   - Open the image list with `i`; healthy images must render as before.
   - If an unreadable image is present, `container image list` exits 0 and warns. Expect the readable images to remain visible and the warning text to appear without turning the screen into a fatal error.
   - With no images, expect the existing empty state. With a deliberately failing command (for example stop the service and retry), expect the existing error/retry behavior.
   - Automated coverage is required for the warning path; a live unreadable image is not always available.

4. **Kubernetes command family check**
   - Run `container k8s --help`; expect `Error: unknown command 'k8s'` (exit 64) on 1.8.0.
   - Open `k` in actui; expect `container cluster list` behavior, `N` per-node toggle, create with worker sizing and `--shared-image-store`, write-config, and delete. No `container k8s` syntax may appear in previews or docs.
   - Confirm `container cluster write-config` output uses the CLI's owner-only permission behavior (upstream 1.8.0 fix).

5. **Documentation check**
   - `README.md` states Apple Container 1.8.0, macOS 27.x on Apple Silicon, the `f` label filter, the export command sequence and overwrite rule, the image-list warning behavior, and the 1.8.0 security-fix rationale.
   - `grep -rniE "1\.7\.1|container export --image|container k8s" README.md docs/ .github/agents/ src/ tests/` returns no stale current-guidance references (historical specs under `specs/` are excluded). Comments in `src/services/kubernetes_parser.go` and version strings in `src/ui/ui_flow_test.go` must be updated to 1.8.0.
   - `docs/user-guide.md` and `docs/ai-menu-map.md` identify `container cluster` as the only local-cluster family and state that `container k8s` is not valid.

6. **Unchanged flows spot-check**
   - Container start/stop/delete/commit previews, machine create/edit, image pull/build/prune, registries, and daemon start/stop behave exactly as before except for the updated version strings.

## Automated gate

```bash
gofmt -l ./...
go vet ./...
go test ./...
```

All tests must pass, including:

- `ListContainersBuilder` label composition and validation;
- container-list filter UI flows (apply, refresh, clear, empty state, invalid input, quit guard);
- export plan commit/save composition, overwrite detection, directory rejection, and execution/cleanup behavior;
- image-list warning rendering and non-fatal success path;
- documentation required/forbidden string checks.
