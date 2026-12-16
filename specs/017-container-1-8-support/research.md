# Research: Container 1.8 Support

**Feature**: specs/017-container-1-8-support/spec.md | **Date**: 2026-12-16
**Method**: installed `container 1.8.0` help output and live behavior, apple/container 1.8.0 release notes (`https://github.com/apple/container/releases/tag/1.8.0`), and the upstream `1.7.1...1.8.0` compare/command-reference diff.

## Verified CLI facts (1.8.0 installed, author machine macOS 27.3)

- `container --version` reports `container CLI version 1.8.0 (build: release, commit: 762220b)`; `sw_vers` reports `ProductVersion 27.3`.
- `container k8s --help` fails with `Error: unknown command 'k8s'` (exit 64) on 1.8.0. The only local-cluster command family is `container cluster` (`create`, `delete/rm`, `list/ls`, `write-config`). The user asked to map `container k8s` directly; the verified answer is that the legacy alias remains removed and must not be offered or documented as current syntax.
- `container list --help` on 1.8.0: `container list [--all] [--label <label> ...] [--format <format>] [--quiet] [--debug]`. The new `-l, --label` accepts `key` (presence) or `key=value` (exact value) and is repeatable.
- Live label-filter matrix on 1.8.0 (using the builder container's labels): `--label com.apple.container.plugin` returned only `buildkit`; `--label com.apple.container.plugin=builder` returned only `buildkit`; two `--label` flags combined with AND and returned only `buildkit`; a non-matching value returned a header-only table (empty result). An empty label (`--label ""`) produces `Error: Invalid label filter: label key cannot be empty`.
- Upstream `ContainerList.swift` confirms: first `=` splits key from value, empty key is invalid, `key=` is allowed (empty value), values are matched literally (regex metacharacters escaped), and multiple filters combine with AND. The CLI applies server-side prefiltering plus client-side presence/exact checks.
- Live `container list --all` on 1.8.0 prints the table header `ID IMAGE OS ARCH STATE IP CPUS MEMORY STARTED`. actui's parser falls back to its field-based header path (`ID`, `IMAGE`, `STATE`) because the header has no `CONTAINER ID`; the live header parses correctly, so no container-list parser change is required for 1.8.0.
- `container export --help` on 1.8.0: only `-o, --output <output>`. `container export --image ...` fails with `Error: Unknown option '--image'` (exit 64). The upstream `ContainerExport.swift` change for 1.8.0 validates the output path, rejects an existing directory, and replaces an existing file with `rename()` in one step.
- `container commit <id> <reference>` remains the supported way to create an image from a container filesystem. `container image save --output <path> <reference>` writes an OCI-compatible tar archive. A live check saving the same image twice over an existing file returned exit 0 and replaced the file, so `image save` overwrite behavior is safe when the overwrite is explicitly confirmed.
- `container image list` on 1.8.0 omits unreadable images, reports them through a warning, and exits successfully (PR #2647; upstream `ImageList.swift` no longer throws after skipped entries). `container image list --help` is otherwise unchanged.
- `container machine create/set`, `container cluster create/list`, `container build`, `container system`, `container registry`, `container volume`, and `container network` help surfaces show no 1.8.0 changes that affect existing actui workflows. Machine user options (`--user/--uid/--gid/--home`) and volume journaling were already present before 1.8.0 or are outside actui's UI.

## Release-note deltas (1.7.1 -> 1.8.0)

Source: `https://github.com/apple/container/releases/tag/1.8.0` plus the compare API and docs diff.

1. **Security advisories**: EXT4 reader/formatter hardening, Unix socket permission enforcement, and cluster-admin kubeconfig owner-only permissions (GHSA-wjrx-pwwp-2xw3, GHSA-qc5q-w8wf-cxr2, several containerization EXT4 advisories). Relevant to actui only as the upgrade rationale and as a docs statement; no actui-owned code path changes.
2. **Container list label filtering** (`#2435`): the one new interactive CLI capability. In scope.
3. **Image list warning-only behavior** (`#2647`): unreadable images are omitted with a warning and exit 0. In scope for warning visibility.
4. **Container export output handling** (`#2589`): replace an existing file atomically, reject an existing directory. Relevant because actui's export workflow is broken independently (`--image` is not valid), and the replacement semantics inform the overwrite guard.
5. **Volumes**: ordered journaling default, `journal=none`, 512 GiB default size cap and explicit sizing. Out of scope; actui has no volume surface.
6. **Builder debug**: `container builder start --debug` and `[build] debug` opt-in debug/profiling endpoints. Out of scope; actui does not expose builder management and should not enable debug endpoints.
7. **Cluster**: legacy iptables fallback and kubeconfig permission fixes. No CLI shape change; existing cluster workflow remains valid.
8. **Runtime/network/image-load fixes**: periodic rootfs cleanup, network-create cleanup, kernel symlink handling, infra-image load protection. No actui surface.
9. **Upstream README**: macOS requirement wording changes to "macOS 26 or later"; actui keeps its verified macOS 27.x target, so no platform amendment.

## Decisions

### 1. Expose label filtering in the container list with one inline filter field

- Decision: Add an inline filter editor to `ContainerListScreen` (entry key `f`). The field accepts whitespace-separated criteria (`key` or `key=value`), applies them as repeated `--label` flags after `--all`, keeps the filter across refresh, and clears when the field is applied empty. `ListContainersBuilder` gains `Labels []string` and validates each criterion with the same first-`=`/non-empty-key rules as 1.8.0.
- Rationale: No new screen is needed; the list remains the owner of list state. One free-text field mirrors the existing "pass-through spec" pattern used for Kubernetes workers and keeps the CLI semantics exact. The CLI handles literal matching, so actui must not escape or reinterpret values.
- Alternatives considered: a dedicated filter screen — rejected as navigation overhead for a single list flag; structured key/value rows — rejected as form bloat; comma-separated input — rejected because values may contain punctuation and the CLI treats `=` specially. Whitespace separation is unambiguous for label keys/values used in practice and matches existing multi-value inputs.
- Edge: while the filter editor is focused, `q` must not quit the app. `AppModel` currently quits on `q` before screen updates; add a narrow guard for `ScreenContainerList` while `IsFilterEditing()` is true.

### 2. Repair export by committing then saving; confirm overwrites

- Decision: Replace the invalid `container export --image` step with the existing `CommitContainerBuilder` (`container commit <id> <reference>`), keep `ImageSaveBuilder` as the archive step, and keep the existing optional `container image rm` cleanup. Delete `export_container_builder.go`. Detect an existing archive path during `Plan`; carry `ArchiveExists` into the plan and show an explicit overwrite warning in the export preview. Reject an archive path that is an existing directory before execution.
- Rationale: This preserves the current user-visible flow (destination directory, OCI archive, optional temporary-image cleanup) while using only 1.8.0-accepted commands. The commit builder already exists and is tested. A live check confirmed `image save` replaces an existing file, so an explicit overwrite confirmation is the correct guard rather than a hard failure.
- Alternatives considered: use `container export --output <file>` directly — rejected because it produces a filesystem tar rather than the OCI archive the screen promises and removes the temporary-image cleanup flow; keep refusing any existing archive — rejected because 1.8.0 explicitly supports replacement and the generated timestamped name makes collisions rare but recoverable; silently replace — rejected by the command-safety principle.

### 3. Treat image-list warnings as non-fatal and visible

- Decision: Add a warning field to the image-list load message and screen. On a successful `container image list`, surface trimmed stderr as a warning line while rendering the readable images; keep the existing empty state and non-zero error behavior.
- Rationale: 1.8.0 deliberately changed the failure model so one corrupt image does not fail the listing. Ignoring stderr would hide the omitted entries; treating it as an error would contradict the CLI.
- Alternatives considered: parse warning text into structured entries — rejected because the CLI warning format is not a stable contract; show stderr in the result pane only — rejected because the load path currently has no result pane and the warning belongs with the list state.

### 4. Two-step docs and test sweep, no new screen or model persistence

- Decision: Keep `models.Container` unchanged (labels are not displayed, only used as CLI filters), add no persisted state, no new screen constant, and no `messages.go` change. Update `src/ui/app.go` only for the filter-editing quit guard. Reuse existing modals by adding an optional `Warning` string to `CommandPreviewModal`.
- Rationale: The filter is a query over CLI output, and the export plan is transient. This keeps the change small and consistent with the existing architecture.
- Alternatives considered: add labels to `models.Container` and filter locally — rejected because it requires parsing the JSON shape or table labels and would diverge from the CLI's exact matching semantics; add an export overwrite screen — rejected as unnecessary navigation.

### 5. Documentation sweep includes the verified `k8s` alias removal

- Decision: Update README, user guide, AI menu map, binary automation validation profile, copilot instructions, and the documentation integration test. State that `container k8s` is not a valid 1.8.0 alias and that `container cluster` is the only cluster family. Exclude historical specs from stale-version checks.
- Rationale: The user explicitly asked for a README-first documentation refresh and asked to map `container k8s`; the docs must record the verified result so future agents do not reintroduce the alias.
- Alternatives considered: leave historical 1.7.1 specs untouched (chosen — they are records), rewrite them (rejected — loses history), or mention only the version bump (rejected — misses the new capabilities and removed alias).

## Risks

- `container image save` overwrite behavior is empirically verified but not spelled out in its help text; the plan keeps an explicit overwrite confirmation so the UI does not rely on undocumented replacement semantics for safety.
- The CLI's warning text for unreadable images may change; the UI surfaces raw stderr rather than parsing it.
- Whitespace-separated filter input cannot express a label value containing spaces; this is an accepted limitation, documented in the quickstart and user guide. A value containing `=` is supported via first-`=` splitting.
- The filter editor and global `q` binding interact; the plan adds a targeted guard and a UI-flow test so typing `q` in a label does not quit.
- Historical specs under `specs/003`-`016` still mention 1.7.1 and older commands; the docs check must scope stale-version searches to current user-facing files, not the spec archive.
