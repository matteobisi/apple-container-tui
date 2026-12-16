# Implementation Plan: Container 1.8 Support

**Branch**: `017-container-1-8-support` | **Date**: 2026-12-16 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/017-container-1-8-support/spec.md` (update actui from Apple Container 1.7.1 to 1.8.0 + refresh README and internal docs; map `container k8s --help` and consult the 1.8.0 release notes)

## Summary

Apple Container 1.8.0 adds `container list --label` filtering (presence/exact, repeatable AND, literal matching), changes `container image list` to warn on unreadable images while still exiting 0, and changes `container export --output` to replace existing files atomically while rejecting directories. It also ships security fixes and out-of-scope volume/builder changes. The current export flow composes `container export --image`, which 1.8.0 rejects as an unknown option. The plan: add an inline `f` label-filter editor to the container list backed by repeated `--label` flags with CLI-matching validation and a quit-key guard; repair export by committing the stopped container then saving the image, deleting the invalid export builder, and adding an explicit overwrite confirmation when the generated archive already exists; make image-list warnings non-fatal and visible; update all tests; and sweep README, `docs/user-guide.md`, `docs/ai-menu-map.md`, `docs/binary-build-automation.md`, agent instructions, parser/version comments, and the documentation integration test. Verified `container k8s --help` fails with unknown command on 1.8.0; `container cluster` remains the only local-cluster family. See [research.md](./research.md), [data-model.md](./data-model.md), [contracts/commands.md](./contracts/commands.md), [quickstart.md](./quickstart.md).

## Technical Context

**Language/Version**: Go 1.24.2
**Primary Dependencies**: bubbletea v1.3.10, bubbles v1.0.0, lipgloss v1.1.0 (TUI); cobra v1.10.2, viper v1.21.0 (CLI/config)
**Storage**: N/A (local TOML config in `~/Library/Application Support/actui/`, JSONL command logs with rotation; no new persisted state)
**Testing**: `go test ./...` (existing `src/services/services_test.go`, `src/models/models_test.go`, `src/ui/ui_flow_test.go`, `src/ui/ui_additional_test.go`, `src/ui/ui_screens_test.go`, `tests/integration/documentation_test.go`); `go vet ./...`; `gofmt -l`
**Target Platform**: macOS 27.x on Apple Silicon, Apple Container CLI 1.8.0 backend
**Project Type**: CLI terminal UI (single binary `actui`)
**Performance Goals**: Interactive TUI responsiveness; all new work is command-string composition, a single text input, local stat checks, and form/parser handling
**Constraints**: Local-only, no telemetry; every state-changing action MUST show a command preview and require approval; destructive actions keep type-to-confirm; overwrite of an existing export archive requires explicit confirmation; all operations honor `--dry-run`; single-version target (1.8.0, no 1.7.1 fallback)
**Scale/Scope**: ~100 Go files across `src/models`, `src/services`, `src/ui`; 4 spec user stories; one service builder deleted; docs updates to README + user guide + AI menu map + build automation guide + copilot instructions + docs test

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Command-Safe TUI** — Label filtering is read-only and adds no execution path; export changes only the previewed command sequence, keep approval before execution, treat existing archives as destructive (explicit overwrite confirmation), reject directory targets before execution, and honor dry-run. Delete/stop/type-to-confirm semantics are unchanged.
- [x] **II. macOS 27.x + Apple Silicon** — Target unchanged. Upstream's "macOS 26 or later" wording does not alter actui's verified macOS 27.x constitution target; no amendment needed.
- [x] **III. Local-Only Operation** — No network calls, no telemetry, no new persisted state; labels are passed to the local CLI.
- [x] **IV. Clear Observability** — Filter validation errors, export step failures, and image-list warnings surface readably; exports never report success on partial failure; image-list non-zero failures keep the existing error path.
- [x] **V. Tested Command Contracts** — Builder tests for repeated `--label` composition/validation, commit+save export composition, overwrite detection, and directory rejection; UI-flow tests for filter apply/refresh/clear/empty/invalid/quit-guard, export preview/overwrite/cleanup, and image warning rendering; docs test updated.
- [x] **Workflow gates** — Explicit command mapping in [contracts/commands.md](./contracts/commands.md); all state-changing actions keep dry-run + confirm copy; manual verification on macOS 27.x per [quickstart.md](./quickstart.md); semver release via existing automation.

Post-design re-check: no new violations introduced. Removing `export_container_builder.go` reduces dead/unsupported command surface; no new screen, app state, or persistence is added (only a narrow `app.go` quit guard). No complexity exceptions needed.

## Project Structure

### Documentation (this feature)

```text
specs/017-container-1-8-support/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── commands.md      # Phase 1 output (exact CLI mapping)
├── checklists/
│   └── requirements.md  # Spec quality gate (all pass)
├── spec.md              # Feature specification
└── tasks.md             # Phase 2 output (/speckit.tasks - NOT created here)
```

### Source Code (repository root)

```text
src/
├── services/
│   ├── list_containers_builder.go  # +Labels []string, repeated --label, CLI-matching validation
│   ├── export_workflow.go          # commit+save sequence, ArchiveExists detection, directory rejection
│   ├── export_container_builder.go # DELETED (composes unsupported `container export --image`)
│   ├── commit_container_builder.go # reused (unchanged)
│   ├── image_save_builder.go       # reused (unchanged)
│   ├── kubernetes_parser.go        # version comments 1.7.1 -> 1.8.0 (behavior unchanged)
│   └── services_test.go            # label + export plan/execute tests
├── ui/
│   ├── container_list.go           # inline `f` filter editor, filter state, empty state, fetch with labels
│   ├── container_export.go         # commit+save preview, overwrite warning/title, plan reset on cancel
│   ├── image_list.go               # warningMsg field + rendering, capture stderr on success
│   ├── command_preview.go          # optional Warning string rendered in preview modal
│   ├── app.go                      # don't quit on `q` while filter editor is focused
│   ├── ui_flow_test.go             # filter flows + version strings -> 1.8.0
│   ├── ui_additional_test.go       # export preview/overwrite/cleanup tests
│   └── ui_screens_test.go          # image warning + filter fetch tests
cmd/actui/                          # unchanged entry points
tests/integration/
└── documentation_test.go           # required/forbidden strings -> 1.8.0, --label, export mapping, k8s alias
docs/
├── ai-menu-map.md                  # filter entry, export ownership, image warnings, 1.8.0, k8s alias removed
├── user-guide.md                   # 1.8.0 prerequisites/workflows, label filter, export, image warnings
└── binary-build-automation.md      # validation profile version 1.8.0
.github/agents/
└── copilot-instructions.md         # 1.8.0 backend note / last updated
README.md                           # 1.8.0 backend, label filter key, export behavior, image warning, security rationale
```

**Structure Decision**: Single-project layout (existing `src/{models,services,ui}` + `cmd/actui` + `docs/`). No new screen: the container list owns filter state inline, export reuses existing builders, and image-list warnings extend existing transient state. `export_container_builder.go` is deleted following the existing builder lifecycle.

## Complexity Tracking

No constitution violations; this section intentionally left empty.
