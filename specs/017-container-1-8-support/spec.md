# Feature Specification: Container 1.8 Support

**Feature Branch**: `017-container-1-8-support`
**Created**: 2026-12-16
**Status**: Draft
**Input**: User description: "i want to update the actui code, respecting the what’s new included in last release. Current release was build on container 1.7.1 now we are 1.8.0. you could use the official apple container help command and see the GitHub documentation. installed on this mac i’ve already updated container to 1.8.0. also update all internal documentation starting from readme.md"

Verified baseline on the author machine: `container CLI version 1.8.0 (build: release, commit: 762220b)`, `sw_vers ProductVersion 27.3`. Upstream 1.8.0 highlights source: Apple Container 1.8.0 release notes and installed `--help` output. Relevant deltas from 1.7.1: `container list` gains repeatable `--label` filtering (presence `key` or exact `key=value`, logical AND, literal matching); `container export --output` now replaces an existing file in one step and rejects an existing directory; `container image list` now warns about unreadable images but still exits successfully; volume journaling defaults and size caps change; builder debug logging becomes opt-in; security advisories cover EXT4 parsing, Unix socket permissions, and cluster-admin kubeconfig permissions. Installed 1.8.0 rejects `container export --image`, which the current export workflow still composes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Filter containers by label (Priority: P1)

A developer with many containers filters the container list by one or more labels so they can focus on a subset without losing the keyboard-driven workflow.

Apple Container 1.8.0 adds repeatable `container list --label <key>` (label present) and `--label <key>=<value>` (exact literal value) filtering. Multiple filters combine with logical AND, and the existing `--all` behavior still determines whether stopped containers are included.

**Why this priority**: Label filtering is the only new interactive CLI capability in 1.8.0 that maps directly to an existing actui screen. Without it the update exposes no new user value.

**Independent Test**: With Apple Container 1.8.0 installed and containers carrying labels, open the container list, apply a presence filter, an exact `key=value` filter, and two filters together, confirm the visible rows match what `container list --all --label ...` returns, then clear the filter and confirm the full list returns.

**Acceptance Scenarios**:

1. **Given** the container list is open and containers carry labels, **When** the developer applies a label-presence filter, **Then** only containers carrying that label are listed and the command preview/refresh uses the corresponding 1.8.0 `--label` argument.
2. **Given** a `key=value` filter is applied, **When** the list refreshes, **Then** only containers whose label value matches exactly are shown, including values containing regex-special characters such as `1.0.0` or `foo+bar`.
3. **Given** two label filters are active, **When** the list refreshes, **Then** only containers matching both filters are shown.
4. **Given** a filter is active, **When** the developer refreshes, then clears the filter, **Then** the filter survives refresh and clearing restores the full list.
5. **Given** a filter matches no containers, **When** the filtered list renders, **Then** a readable empty state appears and the developer can clear the filter without leaving the screen.
6. **Given** an invalid filter such as an empty key, **When** the developer confirms it, **Then** a readable validation message appears before anything executes.

---

### User Story 2 - Export a stopped container on 1.8.0 (Priority: P1)

A developer exports a stopped container to a local archive and gets a working result on Apple Container 1.8.0.

The current export action composes `container export --image <reference> <container-id>`, but installed 1.8.0 rejects `--image` as an unknown option (`container export` accepts only `--output`). The upgrade must remove that unsupported mapping and use a 1.8.0-accepted sequence that still produces the archive the UI promises.

**Why this priority**: Every export attempt offered by the current release fails on 1.8.0. A supported-state-changing action that cannot run is a release blocker.

**Independent Test**: With Apple Container 1.8.0 installed and a stopped container present, choose Export, inspect the previewed command sequence, confirm, and verify an archive appears in the chosen destination directory. Repeat with an already-existing archive name and with a directory at the computed archive path.

**Acceptance Scenarios**:

1. **Given** a stopped container and a valid destination directory, **When** the developer confirms Export, **Then** the preview contains only commands accepted by 1.8.0, the archive is written, and success is reported.
2. **Given** the computed archive path already exists, **When** Export is planned, **Then** the preview explicitly identifies the overwrite and requires explicit confirmation before replacing the existing file.
3. **Given** the developer cancels an overwrite, **When** they return to the export screen, **Then** the existing archive is left untouched.
4. **Given** the computed archive path is an existing directory, **When** Export is planned, **Then** a readable error appears before anything executes.
5. **Given** dry-run mode is active, **When** the developer approves Export, **Then** no command executes and every intended command is displayed.
6. **Given** a running container is selected, **When** the submenu is shown, **Then** Export is not offered (unchanged behavior).

---

### User Story 3 - List images when some entries are unreadable (Priority: P2)

A developer lists local images when one or more image records are corrupt or unreadable and still sees the healthy images instead of a failed screen.

Apple Container 1.8.0 changed `container image list` to warn about unreadable images, omit them, and still exit successfully. actui must treat that outcome as a successful listing with a visible warning rather than a fatal error.

**Why this priority**: 1.8.0 deliberately changes the failure model for image listing; silently ignoring the warning or treating the listing as failed would mislead users.

**Independent Test**: With Apple Container 1.8.0 installed and at least one unreadable image present, open the image list and confirm readable images render, the warning is visible, and the screen remains usable. Then test an empty list and a genuinely failing command.

**Acceptance Scenarios**:

1. **Given** one or more unreadable images, **When** the image list loads, **Then** readable images are shown, the CLI warning is surfaced readably, and the listing is not reported as a fatal failure.
2. **Given** no images exist, **When** the image list loads, **Then** a readable empty state appears.
3. **Given** the image list command fails with a non-zero outcome, **When** the screen updates, **Then** the error is surfaced with the existing retry/navigation behavior.

---

### User Story 4 - Find current 1.8.0 guidance in README and docs (Priority: P2)

A developer or contributor reads the README and internal guides and learns that Apple Container 1.8.0 is the supported backend, how label filtering works, how export behaves on 1.8.0, how unreadable images are reported, and why upgrading is recommended.

**Why this priority**: The user explicitly requested a full documentation refresh starting with the README. Without it users will follow stale 1.7.1 guidance and miss the new label capability and changed export/image behavior.

**Independent Test**: Using only the updated README plus internal guides, describe the supported Container version, the label filter syntax, the export outcome and overwrite rule, the image-listing warning behavior, and the 1.8.0 security rationale.

**Acceptance Scenarios**:

1. **Given** a developer reads the README, **When** they look for supported versions and workflows, **Then** they find Apple Container 1.8.0, macOS 27.x on Apple Silicon, the label filter entry point, and the current export and image-listing behavior.
2. **Given** a contributor changes the container list or export flow, **When** they consult internal documentation, **Then** they can identify screen ownership, command mapping, overwrite safety, and the version policy without conflicting instructions.
3. **Given** the documentation sweep is complete, **When** user-facing docs are searched for `1.7.1`, **Then** no stale current-guidance reference remains (historical feature specs under `specs/` are excluded).

### Edge Cases

- A label filter with an empty key, or an empty filter, must fail validation before any command runs; a value containing `=` must follow the CLI's first-`=` split semantics.
- Label values containing regex metacharacters must match literally, matching the 1.8.0 CLI behavior.
- A filtered list may become empty after a refresh or label change; the screen must keep the active filter visible and offer a clear route back to the full list.
- The selected row may disappear when the filter or refresh changes the visible set; actions must not target a hidden row, and a readable selection error must appear when nothing is selected.
- An older CLI without `--label` support must produce a readable error and preserve navigation; dual-version fallback is out of scope.
- An archive file may appear at the destination between preview and execution; the plan must make the overwrite decision explicit, and the CLI's replacement behavior must never be reported as a failure.
- Export may fail partway through the command sequence; the system must surface which step failed, must not report success, and must only offer cleanup after the archive is written.
- The image list may contain a mix of readable and unreadable entries with a warning on stderr and a successful exit; the warning must not erase or fail the readable list.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST target Apple Container 1.8.0 and MUST compose only subcommands and flags accepted by the installed 1.8.0 CLI; unsupported forms such as `container export --image` MUST NOT appear in any preview, builder, test, or documentation.
- **FR-002**: The container list MUST support label filtering through one or more criteria: presence (`key`) and exact value (`key=value`), combined with logical AND, while preserving the existing include-stopped (`--all`) behavior.
- **FR-003**: The container list MUST provide a visible filter control that shows the active filter, survives refresh, and can be cleared to restore the full list.
- **FR-004**: The application MUST validate label filters before execution; an empty filter or empty label key MUST produce a readable message and MUST NOT execute a command.
- **FR-005**: Actions taken from a filtered list MUST operate on the selected visible container only; when no visible row is selected, the action MUST fail with a readable message instead of targeting a hidden row.
- **FR-006**: The export workflow MUST use only 1.8.0-accepted commands to produce the archive the UI describes, and every step MUST be shown in the command preview.
- **FR-007**: Before executing an export whose computed archive path already exists, the application MUST require explicit confirmation; cancellation MUST leave the existing file untouched. If the computed archive path is a directory, the application MUST reject it with a readable pre-execution error.
- **FR-008**: Export MUST honor dry-run mode, report partial failures without claiming success, and only offer temporary-image cleanup after a successful archive write.
- **FR-009**: Image listing MUST treat a successful exit with unreadable-image warnings as a successful partial listing: readable images are shown, the warning is surfaced, and the screen remains usable. Non-zero failures and empty results MUST keep their existing readable states.
- **FR-010**: Automated checks MUST cover label filter command composition and validation, filtered-list selection behavior, the export command mapping and overwrite guard, image-listing warning tolerance, and the required documentation strings.
- **FR-011**: The README MUST document Apple Container 1.8.0 as the supported backend, macOS 27.x on Apple Silicon as the platform, the label filter capability, the export overwrite/error behavior, the image-listing warning behavior, and the 1.8.0 security-fix rationale for upgrading.
- **FR-012**: Internal guides that describe navigation, command ownership, validation environments, or release prerequisites (the user guide, AI menu map, binary-build automation guide, and agent instructions) MUST be updated to match the new behavior without conflicting instructions.
- **FR-013**: Current user-facing documentation MUST NOT claim 1.7.1 as the supported backend; historical feature specifications under `specs/` remain as historical records and are excluded from this sweep.

### Key Entities

- **Label Filter**: One or more criteria applied to the container list, each either a presence check on a label key or an exact match on a key/value pair; carries validation state and an active/inactive presentation state.
- **Filtered Container List**: The visible subset of containers, the active label filter, the selected row, and the empty/error state shown when the subset has no rows.
- **Export Request**: A stopped container, a destination directory, the computed archive path, an explicit overwrite decision, the previewed command sequence, any temporary image reference, and the final success/failure outcome.
- **Image Listing**: The readable images returned by the CLI, any omitted unreadable entries, the associated warning text, and the overall success/empty/failure state.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With Apple Container 1.8.0 installed, 100% of tested container-list filters (presence, exact value, and multiple filters) produce the same visible containers as the equivalent 1.8.0 `container list --all --label` invocation.
- **SC-002**: A developer can apply, see, refresh, and clear a label filter without leaving the container list; 100% of invalid filters are rejected before any command executes.
- **SC-003**: On 1.8.0, 100% of tested exports of stopped containers to valid destinations produce an archive and report success, with zero previews containing a command rejected by the CLI.
- **SC-004**: Existing destination files are never replaced without an explicit overwrite confirmation, and 100% of directory destinations produce a readable pre-execution error.
- **SC-005**: When at least one image is unreadable, the image list still shows the readable images and the warning, and never reports the whole listing as failed solely because of unreadable entries.
- **SC-006**: Documentation review confirms the README and every affected internal guide describe the 1.8.0 backend and the new behaviors, with zero stale current-guidance references to 1.7.1.

## Assumptions

- Target environment is macOS 27.x on Apple Silicon with Apple Container 1.8.0 installed (verified on the author's machine via `container --version`: 1.8.0 build release commit `762220b`, and `sw_vers`: macOS 27.3). Compatibility shims for 1.7.1 and older are out of scope.
- The label filter follows installed 1.8.0 semantics: repeatable `--label` options combine with AND, a bare key checks presence, `key=value` checks an exact literal value, the first `=` splits key from value, and an empty key is invalid.
- A dedicated filter key (`f`) is the reasonable default for entering and clearing the filter; the final key binding may be adjusted during planning without changing behavior.
- The export fix preserves the existing user-visible flow: choose a destination directory, preview a multi-step command sequence, produce an OCI archive, and offer optional cleanup of a temporary image. A valid 1.8.0 sequence (`container commit` followed by `container image save`, or `container export --output`) satisfies the requirement; the exact command choice is a planning decision.
- Overwriting an existing archive is treated as destructive and therefore requires explicit confirmation, consistent with the project's command-safety principle.
- Apple Container 1.8.0's upstream macOS statement ("macOS 26 or later") does not change actui's verified macOS 27.x target; no platform-target amendment is required.
- Out of scope: volume journaling defaults and size caps, network changes, builder debug/profiling options, unchanged machine user options, Kubernetes cluster CLI changes (none found), the already-removed cluster load-image workflow, and new CLI families not currently exposed by actui (`push`, `tag`, `copy`, `kill`, `run`).
- The 1.8.0 security advisories (EXT4 parsing, Unix socket permissions, cluster-admin kubeconfig permissions) affect the backend, not an actui-owned code path; they are documented as the upgrade rationale, and `cluster write-config` continues to use the CLI's owner-only output.
