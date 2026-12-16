# Data Model: Container 1.8 Support

**Feature**: specs/017-container-1-8-support/spec.md | **Date**: 2026-12-16

No new persisted models and no new screens. All added entities are transient TUI state plus CLI arguments. Existing `models.Container`, `models.Image`, `models.Command`, and `models.Result` remain unchanged; labels are not displayed or stored on the container model.

## Entities

### Label Filter (transient UI + command input)

- State owned by `ContainerListScreen`:
  - `filterEditing bool`: whether the inline filter field currently owns key input.
  - `filterInput textinput.Model`: the padded-editing field (placeholder `key or key=value ...`, prompt `Filter: `).
  - `labels []string`: the applied criteria, each trimmed and validated.
- One criterion is either:
  - presence: `key` (key must be non-empty, no `=`), or
  - exact value: `key=value` (split at the first `=`; key must be non-empty; value may be empty and may contain further `=`).
- Multiple criteria are whitespace-separated in the input and become repeated `--label` flags, combined by the CLI with logical AND.
- Validation rules:
  - apply empty input -> clear `labels` and fetch the full list;
  - reject empty criterion, empty key (`=value`), and any criterion whose key is only whitespace;
  - do not escape, trim inside, or reinterpret values; the 1.8.0 CLI matches values literally.
- State transitions:
  - list idle -> press `f` -> editing (input pre-filled from `labels`);
  - editing + `enter` -> validate; on error stay editing and show `errorMsg`; on success store `labels`, leave editing, force-fetch with the new flags, reset cursor to 0;
  - editing + `esc` -> cancel edits and restore the input value to the previously applied `labels`;
  - idle with `labels` + `r` -> refresh with the same `labels`;
  - idle + clear via `f` then empty `enter` -> full list.
- Empty state: if loaded and zero containers with `labels` active, show a readable filter-specific empty state; if no filter is active, show a generic no-containers state.

### Filtered Container List (transient screen state)

- Fields: visible `[]models.Container` (the filtered CLI result), active `labels []string`, `cursor int` bounded to the visible set, `hasLoaded bool`, `loading bool`, `errorMsg string`.
- Selection invariant: actions (`enter`, `s`, `t`, `d`) read only the visible `containers[cursor]`. If the filtered set is empty or the cursor is out of range, `selectedContainer()` returns false and sets `no container selected`; no hidden row is ever targeted.
- Refresh invariant: `fetchContainersCmd(force)` builds `ListContainersBuilder{Labels: m.labels}` so both `r` and post-action refreshes keep the filter.
- Quit-input invariant: `IsFilterEditing()` returns true only while editing, and `AppModel` skips the global `q` quit binding on `ScreenContainerList` in that state.

### Container Export Plan (transient service state, extended)

- Existing fields remain: `Container`, `DestinationDirectory`, `GeneratedImageRef`, `ArchivePath`, `Commands`, `CleanupCommand`.
- New field: `ArchiveExists bool` — true when `os.Stat(archivePath)` finds an existing regular file at plan time.
- Commands after the change:
  1. `container commit <container-id> <generated-image-ref>` (reuses `CommitContainerBuilder`);
  2. `container image save --output <archive-path> <generated-image-ref>`.
  - `CleanupCommand` stays `container image rm <generated-image-ref>` and is offered only after a successful archive write.
- Validation rules:
  - only stopped containers are exportable (unchanged);
  - destination must exist and be a directory (unchanged);
  - if the computed archive path exists and is a directory, `Plan` returns a readable pre-execution error;
  - if it exists and is a regular file, `Plan` succeeds with `ArchiveExists=true`;
  - any other stat error returns a wrapped plan error.
- UI confirmation rule: when `ArchiveExists` is true, the export preview must identify that the existing archive will be replaced (preview title/warning) and require the developer's explicit `y`/`enter` confirmation before `Execute`; cancel clears the plan without execution. Dry-run still displays the same preview and takes no action.
- Partial failure: if either command fails, `Execute` joins stdout/stderr for the completed steps and returns the error without claiming success; cleanup is not offered.

### Image Listing Warning (transient screen state)

- New field on `ImageListScreen`: `warningMsg string`.
- New field on `imageListLoadedMsg`: `warning string` (trimmed stderr from a successful `container image list`).
- Behavior:
  - success + warning -> show readable images, set `warningMsg`, keep `errorMsg` empty unless there are no images;
  - success + no warning -> clear `warningMsg`;
  - non-zero/parse failure -> keep existing `errorMsg` path;
  - empty images -> existing `No images found` state.
- The CLI omits unreadable entries itself; actui does not synthesize rows for them.

## Relationships

- `LabelFilter` (0..n criteria) -> filters the `Filtered Container List` through repeated `--label` flags; clearing removes all criteria. No relationship to `models.Container` fields.
- `Container Export Plan` -> `Container` (stopped, 1) + `DestinationDirectory` (1) -> generated `ArchivePath` (1) + temporary `GeneratedImageRef` (1) + 0..1 cleanup command.
- `Image Listing Warning` -> `ImageListScreen` (1) -> 0..n displayed images; warning is independent of the displayed rows.
- No screen constants, `messages.go`, or app model fields are added or removed; `app.go` gains only the quit-guard check.
