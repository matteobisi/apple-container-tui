# Tasks: Container 1.8 Support

**Input**: Design documents from `/specs/017-container-1-8-support/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/commands.md, quickstart.md
**Branch**: `017-container-1-8-support`

**Tests**: Spec FR-010 explicitly requires automated checks for label filtering, export command mapping/overwrite guard, image-listing warning tolerance, and documentation strings. Constitution V mandates builder/parser/UI-flow test coverage — test tasks are included per story.

**Organization**: Tasks are grouped by user story for independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story (US1, US2, US3, US4)
- Exact file paths in every description

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Confirm the baseline is green and the 1.8.0 CLI is installed before editing code

- [X] T001 Verify baseline from repo root: `go build ./...`, `go vet ./...`, `go test ./...`; confirm `container --version` reports 1.8.0 (commit `762220b`) and `sw_vers` reports macOS 27.x; record results in task notes
- [X] T002 Confirm 1.8.0 CLI contract against `specs/017-container-1-8-support/contracts/commands.md`: run `container list --help`, `container k8s --help` (expect unknown command/exit 64), `container export --help` (no `--image`), `container image list --help`, and live label-filter comparisons on an existing labelled container; record results

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: No shared code changes are required before story work; confirm the installed CLI behavior and the command contract are settled so every story can implement independently

**⚠️ CRITICAL**: T001–T002 must be complete before story validation; no new screen constant, `messages.go`, or persisted model is added in this feature

**Checkpoint**: Baseline is green and the 1.8.0 command contract is confirmed — user story implementation can begin

---

## Phase 3: User Story 1 - Filter containers by label (Priority: P1) 🎯 MVP

**Goal**: The container list supports inline label filtering (`f`) with repeatable `--label` criteria, CLI-matching validation, refresh persistence, clear/empty-state behavior, and no interaction with the global quit key

**Independent Test**: With Apple Container 1.8.0 installed and labelled containers present, press `f`, apply presence, exact `key=value`, and two combined filters, confirm visible rows match `container list --all --label ...`, refresh, clear the filter, test invalid/empty-filter behavior, and type `q` inside a label without quitting (spec US1)

### Tests for User Story 1

- [X] T003 [P] [US1] Extend `TestListContainersBuilder` in `src/services/services_test.go`: `Labels: []string{"env=prod", "tier"}` builds `container list --all --label env=prod --label tier`; no labels builds only `list --all`; empty criterion, `=value`, and key-only-whitespace return validation errors; `key=` is allowed; a value containing `=` keeps the first-`=` split and is passed verbatim
- [X] T004 [P] [US1] Add filter UI-flow tests in `src/ui/ui_flow_test.go`: pressing `f` enters filter editing; `enter` sets `labels` and force-fetches with `ListContainersBuilder{Labels: ...}`; invalid input sets `errorMsg` without executing a command; `r` preserves active labels; `f` then empty `enter` clears labels and restores the full list; a filtered empty result renders a filter-specific empty state; `esc` cancels edits and restores the applied filter text
- [X] T005 [P] [US1] Add quit-guard test in `src/ui/ui_additional_test.go`: `AppModel` on `ScreenContainerList` while the filter editor is focused ignores `q`/`ctrl+c` quit; with the editor unfocused, the existing quit binding still fires

### Implementation for User Story 1

- [X] T006 [US1] Extend `ListContainersBuilder` in `src/services/list_containers_builder.go` with `Labels []string`, `Validate()` mirroring CLI semantics (trim each criterion; reject empty criterion/empty key; allow empty value; first `=` split; pass values verbatim), and `Build()` appending repeated `--label <criterion>` after `--all` (depends on T003)
- [X] T007 [US1] Implement the inline filter editor and state in `src/ui/container_list.go`: add `filterInput textinput.Model`, `filterEditing bool`, `labels []string`, `IsFilterEditing()`, focus/blink handling, `f` to open (pre-filled from `labels`), `enter` to validate/apply/clear, `esc` to cancel, `r` and post-action refreshes to keep `labels`, cursor reset to 0 on apply, filter input and active-filter lines in `View`, filter-specific empty state, and updated key hints (`f=filter`) (depends on T006)
- [X] T008 [US1] Add the filter-editing quit guard in `src/ui/app.go`: skip the global `q`/`ctrl+c` quit binding when `m.active == ScreenContainerList` and `m.containerList.IsFilterEditing()` returns true (depends on T007)

**Checkpoint**: `go test ./src/services ./src/ui` passes; US1 is independently testable via quickstart scenario 1; no new screen or `messages.go` changes exist

---

## Phase 4: User Story 2 - Export a stopped container on 1.8.0 (Priority: P1)

**Goal**: Export uses only 1.8.0-accepted commands (`container commit` + `container image save`), keeps OCI archive and optional temp-image cleanup, requires explicit confirmation before replacing an existing archive, and rejects a directory at the computed archive path

**Independent Test**: With Apple Container 1.8.0 installed and a stopped container present, choose Export, confirm the preview shows `container commit` then `container image save`, verify the archive is written, repeat with an existing archive (overwrite prompt), directory target (pre-execution error), cancel, and dry-run (spec US2)

### Tests for User Story 2

- [X] T009 [P] [US2] Update `TestExportWorkflowPlanAndExecute` in `src/services/services_test.go` and add cases: plan commands are `container commit <id> <generated-ref>` then `container image save --output <archive> <generated-ref>`; assert no `export`/`--image` arg; cleanup remains `container image rm <generated-ref>`; existing regular file at the computed archive path sets `ArchiveExists=true`; an existing directory at the computed archive path returns an error; partial commit/save failure returns error without success or cleanup
- [X] T010 [P] [US2] Update export UI tests in `src/ui/ui_additional_test.go`: preview has 2 commands with commit first; inject a fixed clock and pre-create the computed archive to assert the overwrite-specific preview title/warning; cancel clears the plan; directory-at-archive-path plan error surfaces in `errorMsg`; cleanup prompt after success and `retained` behavior remain unchanged

### Implementation for User Story 2

- [X] T011 [US2] Update `ExportWorkflowService` in `src/services/export_workflow.go`: replace `ExportContainerBuilder` with `CommitContainerBuilder`; set `ArchiveExists` by `os.Stat` on the computed archive path (regular file -> true, directory -> readable error, other stat error -> wrapped error); rename execution step labels from export to commit; keep save then optional cleanup and partial-failure reporting (depends on T009)
- [X] T012 [US2] Delete `src/services/export_container_builder.go` after removing all references; confirm no `container export --image` composition remains in `src/services`
- [X] T013 [P] [US2] Extend `CommandPreviewModal` in `src/ui/command_preview.go` with an optional `Warning string` rendered via `RenderWarning` when non-empty; leave existing zero-value rendering unchanged
- [X] T014 [US2] Update `ContainerExportScreen` in `src/ui/container_export.go`: add injectable `Now func() time.Time` defaulting to `time.Now` and pass it to the workflow; when `plan.ArchiveExists` is true set the preview title/warning to identify replacement; clear `plan` when the preview is canceled; surface directory/plan errors; keep dry-run, progress, result, and cleanup flow intact (depends on T011, T013)

**Checkpoint**: `go test ./src/services ./src/ui` passes; export preview contains only 1.8.0-accepted commands; overwrite never happens without preview confirmation; US2 independently testable via quickstart scenario 2

---

## Phase 5: User Story 3 - List images when some entries are unreadable (Priority: P2)

**Goal**: A successful `container image list` with unreadable-image warnings renders readable images and surfaces the warning without failing the screen; non-zero failures and empty states keep existing behavior

**Independent Test**: With Apple Container 1.8.0 and an unreadable image present, the image list shows readable images plus the warning and remains usable; empty list and non-zero failure states are unchanged (spec US3)

### Tests for User Story 3

- [X] T015 [P] [US3] Add image-list warning tests in `src/ui/ui_screens_test.go`: `imageListLoadedMsg` with images and a `warning` renders the warning and readable rows without setting `errorMsg`; fetching a successful `container image list` with non-empty `result.Stderr` sets `warningMsg`; a warning-free success clears `warningMsg`; non-zero/parse failure still populates `errorMsg`; empty results still show `No images found`

### Implementation for User Story 3

- [X] T016 [US3] Update `src/ui/image_list.go`: add `warningMsg string` to `ImageListScreen`, add `warning string` to `imageListLoadedMsg`, capture `strings.TrimSpace(result.Stderr)` on success in `fetchImagesCmd`, clear/populate `warningMsg` on loaded messages, and render it with `RenderWarning` in `View` while keeping the existing empty/error/action paths unchanged (depends on T015)

**Checkpoint**: `go test ./src/ui` passes; image warning path is covered by unit tests and live behavior matches 1.8.0 quickstart scenario 3

---

## Phase 6: User Story 4 - Find current 1.8.0 guidance in README and docs (Priority: P2)

**Goal**: README and all internal guides describe Apple Container 1.8.0, the label filter, export command/overwrite behavior, image-list warning behavior, the security rationale, and the verified `container k8s` alias removal, with no stale current-guidance references

**Independent Test**: Using only updated README and guides, describe the supported backend/platform, label filter syntax, export flow and overwrite rule, image warning behavior, and `container cluster` ownership; stale-reference grep is clean (spec US4)

### Documentation and tests for User Story 4

- [X] T017 [P] [US4] Update `README.md`: 1.7.1 -> 1.8.0 prerequisite and machine bullet, add the `f` label filter to features/key bindings/overview, describe export as `container commit` + `container image save` with overwrite confirmation, note image-list unreadable warnings, state macOS 27.x on Apple Silicon, and add the 1.8.0 security-fix rationale
- [X] T018 [P] [US4] Update `docs/user-guide.md`: prerequisites/overview to 1.8.0; add a label-filter workflow (`f`, presence/exact, whitespace-separated AND, refresh/clear, empty/invalid behavior); update Export workflow with commit+save mapping, overwrite confirmation, directory error, and dry-run; add image-list warning behavior; replace 1.7.1 strings for machines/registries/Kubernetes; state `container k8s` is not valid on 1.8.0 and `container cluster` is the only local-cluster family
- [X] T019 [P] [US4] Update `docs/ai-menu-map.md`: version strings to 1.8.0; document the container-list filter entry (`f`) and its ownership in `src/ui/container_list.go` / `src/services/list_containers_builder.go`; update ContainerExport ownership to `export_workflow.go`, `commit_container_builder.go`, `image_save_builder.go`, `image_delete_builder.go` (remove `export_container_builder.go`); add image-list warning ownership; update Kubernetes branch to 1.8.0 and note `container k8s` is removed; add a filter change recipe
- [X] T020 [P] [US4] Update `docs/binary-build-automation.md` validation environment profile: Apple container version 1.8.0 (keep macOS 27.x)
- [X] T021 [P] [US4] Update `.github/agents/copilot-instructions.md`: last-updated date and a concise Apple Container 1.8.0 backend note for feature 017
- [X] T022 [P] [US4] Update version comments/messages: `src/services/kubernetes_parser.go` comments 1.7.1 -> 1.8.0 (behavior unchanged) and `src/ui/ui_flow_test.go` assertion messages `container 1.7.1` -> `container 1.8.0`
- [X] T023 [US4] Update `tests/integration/documentation_test.go`: replace required `1.7.1` with `1.8.0`; add required `--label`, `container commit`, `container image save`, overwrite wording, and image-list warning wording to the user-guide checks; add `container export --image`, `container k8s`, and `1.7.1` to the forbidden list; add `1.8.0`/`--label` to README checks and update menu-map required strings (depends on T017–T022)

**Checkpoint**: `grep -rniE "1\.7\.1|container export --image|container k8s" README.md docs/ .github/agents/ src/ tests/` finds no stale current-guidance references (historical specs under `specs/` excluded); documentation test passes

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final validation across all stories

- [X] T024 Run the full quickstart validation in `specs/017-container-1-8-support/quickstart.md` scenarios 1–6 on installed Apple Container 1.8.0 and record results
- [X] T025 Run the automated gate from repo root: `gofmt -l ./...` clean, `go vet ./...` clean, `go test ./...` all pass; fix any failures
- [X] T026 [P] Final stale-reference audit: confirm no `ExportContainerBuilder`, `container export --image`, `container k8s`, or stale `1.7.1` references remain in `src/`, `tests/`, `README.md`, `docs/`, or `.github/agents/` (exclude historical `specs/` records)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: T001–T002 confirm baseline/CLI contract; complete before story validation
- **US1 (Phase 3)**: Depends on baseline confirmation; T003–T005 tests can run in parallel; T006 -> T007 -> T008 implementation order
- **US2 (Phase 4)**: Depends on baseline confirmation; T009–T010 tests can run in parallel; T011 -> T012 deletion and T013 modal can run in parallel after T011; T014 depends on T011 and T013
- **US3 (Phase 5)**: Depends on baseline confirmation; T015 then T016
- **US4 (Phase 6)**: Depends on code contract settling (Phases 3–5) for accurate command strings; T017–T022 touch different files and can run in parallel; T023 depends on them
- **Polish (Phase 7)**: Depends on all stories complete; T024–T025 after T023; T026 after all changes

### User Story Dependencies

- **US1 (P1)**: Independent of US2–US4; starts after T001–T002
- **US2 (P1)**: Independent of US1/US3/US4; starts after T001–T002; shares `src/services/services_test.go` and `src/ui/ui_additional_test.go` with US1 test edits, so run US2 test tasks after US1 test tasks or coordinate the edits
- **US3 (P2)**: Independent of US1/US2/US4; starts after T001–T002; uses only `src/ui/image_list.go` and `src/ui/ui_screens_test.go`
- **US4 (P2)**: Documentation depends on finalized code strings from US1–US3, so run after those code phases settle

### Within Each User Story

- Tests are written alongside implementation and must fail before the corresponding implementation task completes
- Service/builder changes before UI wiring before app/documentation integration
- Each story checkpoint must pass `go test` before moving to the next priority

### Parallel Opportunities

- T003, T004, T005 (different test files) can run in parallel
- T009, T010 (different test files) can run in parallel
- T012 and T013 (different files, after T011) can run in parallel
- T017–T022 (six documentation/comment files) can run in parallel
- T026 can run while T024 manual validation is being recorded

---

## Parallel Example: User Story 1 tests

```bash
# Launch all US1 test tasks together (different files, no dependencies):
Task: "Extend ListContainersBuilder tests in src/services/services_test.go per T003"
Task: "Add container-list filter flow tests in src/ui/ui_flow_test.go per T004"
Task: "Add filter quit-guard test in src/ui/ui_additional_test.go per T005"
```

## Parallel Example: User Story 4 docs

```bash
# Launch documentation updates together (different files):
Task: "Update README.md per T017"
Task: "Update docs/user-guide.md per T018"
Task: "Update docs/ai-menu-map.md per T019"
Task: "Update docs/binary-build-automation.md per T020"
Task: "Update .github/agents/copilot-instructions.md per T021"
Task: "Update version comments in src/services/kubernetes_parser.go and src/ui/ui_flow_test.go per T022"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001–T002)
2. Complete Phase 3: US1 tests + implementation (T003–T008)
3. **STOP and VALIDATE**: `go test ./src/services ./src/ui`; manual `f` filter workflow matches live `container list --all --label ...` and `q` does not quit while editing
4. Deploy/demo if ready

### Incremental Delivery

1. Setup + contract confirmation -> baseline ready
2. + US1 -> label filtering usable (MVP)
3. + US2 -> export repaired with overwrite safety and only 1.8.0 commands
4. + US3 -> image-list warnings visible without failing the screen
5. + US4 -> README and internal docs reflect 1.8.0 with no stale guidance
6. + Polish (quickstart + automated gate + stale audit) -> merge

---

## Notes

- Single-version target: Apple Container 1.8.0 only; no 1.7.1 fallback (spec assumption)
- Installed 1.8.0 help is authoritative: `container k8s` is an unknown command (exit 64); `container cluster` is the only cluster family
- `container export --image` is invalid and must not appear anywhere; export uses `container commit` + `container image save`
- Historical specs under `specs/` (including 015/016) are intentionally untouched
- No new screen constant, `messages.go` entry, or persisted model; only `app.go` gains the narrow filter-editing quit guard
- Commit after each task or logical group; stop at checkpoints to validate independently
