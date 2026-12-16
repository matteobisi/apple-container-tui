# AI Menu Map

## Purpose

This document is for AI agents and contributors, not end users.

Use it to answer three questions before editing the TUI:

1. Where does this feature belong in the current menu structure?
2. Which files own that workflow?
3. Which routing and service files must change together?

The canonical sources of truth remain [src/ui/messages.go](src/ui/messages.go) for screen ids and [src/ui/app.go](src/ui/app.go) for navigation.

## Screen Graph

```text
ContainerList
|- ContainerSubmenu
|  |- ContainerLogs
|  |- ContainerShell
|  `- ContainerExport
|- ImageList
|  |- ImageSubmenu
|  |  `- ImageInspect
|  |- ImagePull
|  |- Registries
|  `- FilePicker -> Build
|- MachineList
|  |- MachineSubmenu
|  |  |- MachineInspect
|  |  |- MachineLogs
|  |  `- MachineEditResources
|  `- MachineCreate
|- KubernetesClusterList
|  |- KubernetesClusterSubmenu
|  |  `- KubernetesWriteConfig
|  `- KubernetesCreate
|- DaemonControl
`- Help
```

## Routing Backbone

- Screen ids are declared in [src/ui/messages.go](src/ui/messages.go)
- Screen instances are held and updated in [src/ui/app.go](src/ui/app.go)
- `screenChangeMsg` is the primary navigation message
- `BackToListMsg` returns from nested flows to their parent list view
- `BackToSubmenuMsg` returns from nested container or image detail flows to the active submenu
- Kubernetes forms return to the cluster list or selected-cluster submenu through their screen-change targets
- New screens are not complete until they are added to both the message definitions and the `AppModel` switch logic

## Screen Ownership

| Screen | Purpose | Entry Trigger | Main UI File | Main Service Files |
|--------|---------|---------------|--------------|--------------------|
| ContainerList | Root container browser, inline label filter (`f`, repeated `--label`), and quick actions | App start | [src/ui/container_list.go](src/ui/container_list.go) | [src/services/list_containers_builder.go](src/services/list_containers_builder.go), [src/services/container_parser.go](src/services/container_parser.go) |
| ContainerSubmenu | Contextual actions for the selected container | `enter` on container row | [src/ui/container_submenu.go](src/ui/container_submenu.go) | start, stop, logs, shell, export, commit related services under [src/services](src/services) |
| ContainerLogs | Tail logs for selected container | `logs` action from container submenu | [src/ui/container_logs.go](src/ui/container_logs.go) | [src/services/container_logs_builder.go](src/services/container_logs_builder.go) |
| ContainerShell | Open shell into a running container | `shell` action from container submenu | [src/ui/container_shell.go](src/ui/container_shell.go) | [src/services/container_exec_builder.go](src/services/container_exec_builder.go) |
| ContainerExport | Export stopped container to OCI archive (`container commit` + `container image save`, overwrite confirmation) | `export` action from container submenu | [src/ui/container_export.go](src/ui/container_export.go) | [src/services/export_workflow.go](src/services/export_workflow.go), [src/services/commit_container_builder.go](src/services/commit_container_builder.go), [src/services/image_save_builder.go](src/services/image_save_builder.go), [src/services/image_delete_builder.go](src/services/image_delete_builder.go) |
| ImageList | Root image browser, image-level actions, and non-fatal unreadable-image warning display | `i` from container list | [src/ui/image_list.go](src/ui/image_list.go) | [src/services/image_list_builder.go](src/services/image_list_builder.go), [src/services/container_parser.go](src/services/container_parser.go) |
| ImageSubmenu | Contextual actions for selected image | `enter` on image row | [src/ui/image_submenu.go](src/ui/image_submenu.go) | image inspect and delete services under [src/services](src/services) |
| ImageInspect | Render detailed image metadata | `inspect` action from image submenu | [src/ui/image_inspect.go](src/ui/image_inspect.go) | [src/services/image_inspect_builder.go](src/services/image_inspect_builder.go) |
| ImagePull | Pull image workflow with preview | `p` from image list | [src/ui/image_pull.go](src/ui/image_pull.go) | [src/services/pull_image_builder.go](src/services/pull_image_builder.go) |
| Registries | View runtime-managed registry logins from Apple Container 1.8.0 JSON | `g` from image list | [src/ui/registries.go](src/ui/registries.go) | [src/services/registry_list_builder.go](src/services/registry_list_builder.go), [src/services/registry_parser.go](src/services/registry_parser.go) |
| MachineList | Root container machine browser | `M` from container list | [src/ui/machine_list.go](src/ui/machine_list.go) | [src/services/machine_list_builder.go](src/services/machine_list_builder.go), [src/services/machine_parser.go](src/services/machine_parser.go) |
| MachineSubmenu | Contextual actions for selected machine | `enter` on machine row | [src/ui/machine_submenu.go](src/ui/machine_submenu.go) | start, stop, delete, set-default related services under [src/services](src/services) |
| MachineInspect | Render detailed machine metadata | `inspect` action from machine submenu | [src/ui/machine_inspect.go](src/ui/machine_inspect.go) | [src/services/machine_inspect_builder.go](src/services/machine_inspect_builder.go) |
| MachineLogs | Show logs for selected machine | `logs` action from machine submenu | [src/ui/machine_logs.go](src/ui/machine_logs.go) | [src/services/machine_logs_builder.go](src/services/machine_logs_builder.go) |
| MachineEditResources | Edit CPUs, memory, and home mount | `edit resources` action from machine submenu | [src/ui/machine_edit_resources.go](src/ui/machine_edit_resources.go) | [src/services/machine_set_builder.go](src/services/machine_set_builder.go) |
| MachineCreate | Create a container machine from an image | `c` from machine list | [src/ui/machine_create.go](src/ui/machine_create.go) | [src/services/machine_create_builder.go](src/services/machine_create_builder.go) |
| KubernetesClusterList | Browse local Kubernetes clusters and nodes | `k` from container list | [src/ui/kubernetes_cluster_list.go](src/ui/kubernetes_cluster_list.go) | [src/services/kubernetes_builders.go](src/services/kubernetes_builders.go), [src/services/kubernetes_parser.go](src/services/kubernetes_parser.go) |
| KubernetesClusterSubmenu | Actions for the selected local cluster | `enter` on a cluster row | [src/ui/kubernetes_cluster_submenu.go](src/ui/kubernetes_cluster_submenu.go) | [src/services/kubernetes_builders.go](src/services/kubernetes_builders.go) |
| KubernetesCreate | Create a local cluster with preview | `c` from cluster list or Create from submenu | [src/ui/kubernetes_create.go](src/ui/kubernetes_create.go) | [src/services/kubernetes_builders.go](src/services/kubernetes_builders.go) |
| KubernetesWriteConfig | Write kubeconfig for the selected cluster with preview | Write kubeconfig from cluster submenu | [src/ui/kubernetes_write_config.go](src/ui/kubernetes_write_config.go) | [src/services/kubernetes_builders.go](src/services/kubernetes_builders.go) |
| FilePicker | Select build source file | `b` from image list | [src/ui/file_picker.go](src/ui/file_picker.go) | build source detection services under [src/services](src/services) |
| Build | Build image from selected file | file chosen in file picker | [src/ui/build.go](src/ui/build.go) | [src/services/build_image_builder.go](src/services/build_image_builder.go), [src/services/build_file_detector.go](src/services/build_file_detector.go) |
| DaemonControl | Daemon status and start/stop actions | `m` from container list | [src/ui/daemon_control.go](src/ui/daemon_control.go) | [src/services/check_daemon_builder.go](src/services/check_daemon_builder.go), [src/services/daemon_parser.go](src/services/daemon_parser.go), [src/services/start_daemon_builder.go](src/services/start_daemon_builder.go), [src/services/stop_daemon_builder.go](src/services/stop_daemon_builder.go) |
| Help | Global help and version display | `?` from most screens | [src/ui/help.go](src/ui/help.go) | none |

## Primary Entry Points

### Container Root

- File: [src/ui/container_list.go](src/ui/container_list.go)
- Normal actions:
  - `enter` opens [src/ui/container_submenu.go](src/ui/container_submenu.go)
  - `f` opens the inline label filter (`key` or `key=value`, whitespace-separated, applied as repeated `--label` flags; `esc` cancels and an empty apply clears)
  - `s` previews start
  - `t` previews stop
  - `d` opens delete confirmation
  - `i` opens [src/ui/image_list.go](src/ui/image_list.go)
  - `M` opens [src/ui/machine_list.go](src/ui/machine_list.go)
  - `k` opens [src/ui/kubernetes_cluster_list.go](src/ui/kubernetes_cluster_list.go)
  - `m` opens [src/ui/daemon_control.go](src/ui/daemon_control.go)
  - `?` opens [src/ui/help.go](src/ui/help.go)

### Container Action Branch

- File: [src/ui/container_submenu.go](src/ui/container_submenu.go)
- Option set depends on container state:
  - Running container: stop, logs, shell, commit
  - Stopped container: start, logs, export, commit
- Commit prompts for an image reference inline, then previews `container commit <id> <reference>` via [src/services/commit_container_builder.go](src/services/commit_container_builder.go)
- Export previews `container commit <id> <generated-ref>` then `container image save --output <archive> <generated-ref>` via [src/services/export_workflow.go](src/services/export_workflow.go); an existing archive sets `ArchiveExists` and requires preview confirmation, directory targets fail pre-execution, and cleanup previews `container image rm <generated-ref>`
- If a new container-specific workflow is added, this is the default insertion point

### Container Label Filter

- Inline filter state and the `f` entry live in [src/ui/container_list.go](src/ui/container_list.go) (`filterInput`, `filterEditing`, `labels`, `IsFilterEditing`)
- Criteria composition and validation live in [src/services/list_containers_builder.go](src/services/list_containers_builder.go): whitespace-separated criteria become repeated `--label` flags after `--all`; empty inputs clear, empty keys are rejected, first-`=` splits key/value, and values pass through verbatim
- Filters survive refresh and post-action reloads; actions target only visible rows; [src/ui/app.go](src/ui/app.go) suppresses the global `q` quit while the input is focused

### Image Branch

- File: [src/ui/image_list.go](src/ui/image_list.go)
- Primary actions:
  - `enter` opens [src/ui/image_submenu.go](src/ui/image_submenu.go)
  - `p` opens [src/ui/image_pull.go](src/ui/image_pull.go)
  - `g` opens [src/ui/registries.go](src/ui/registries.go)
  - `b` opens [src/ui/file_picker.go](src/ui/file_picker.go)
  - `n` opens prune confirmation
- Image listing captures successful `container image list` stderr as `warningMsg` and renders it non-fatally alongside readable images (1.8.0 unreadable-image behavior); non-zero exits keep the existing error path
- If a new image-level workflow is added, this is the default insertion point

### Machine Branch

- File: [src/ui/machine_list.go](src/ui/machine_list.go)
- Primary actions:
  - `enter` opens [src/ui/machine_submenu.go](src/ui/machine_submenu.go)
  - `c` opens [src/ui/machine_create.go](src/ui/machine_create.go) (image, name, CPUs, memory, home-mount)
  - `r` refreshes the machine list
- Submenu actions are owned by [src/ui/machine_submenu.go](src/ui/machine_submenu.go): inspect, logs, start/stop, edit resources, set default, delete
- Resource edits route through [src/ui/machine_edit_resources.go](src/ui/machine_edit_resources.go) and [src/services/machine_set_builder.go](src/services/machine_set_builder.go); creation previews via [src/services/machine_create_builder.go](src/services/machine_create_builder.go) (`container machine create`, optional `--cpus/--memory/--home-mount`)
- Machine list parsing is owned by [src/services/machine_parser.go](src/services/machine_parser.go); it must accept Apple Container 1.8.0 `status` and numeric byte `memory` fields as well as older `state`/string-memory fixtures
- Registry parsing is owned by [src/services/registry_parser.go](src/services/registry_parser.go); it must preserve Apple Container 1.8.0 `name`, `username`, `creationDate`, and `modificationDate` fields

### Kubernetes Branch (Apple Container 1.8.0)

- File: [src/ui/container_list.go](src/ui/container_list.go)
- `k` opens [src/ui/kubernetes_cluster_list.go](src/ui/kubernetes_cluster_list.go), which lists with `container cluster list` (one row per cluster) and toggles per-node topology with `N` (`container cluster list --nodes`); `c` opens cluster creation and `enter` opens [src/ui/kubernetes_cluster_submenu.go](src/ui/kubernetes_cluster_submenu.go)
- The submenu owns refresh, delete, create, write-config, and back behavior — there is intentionally no start action (upstream removed it in 1.5.0; 1.6.x/1.7.x/1.8.x `cluster` has no start subcommand) and no load-image action (upstream removed the `cluster load-image` subcommand in the previous minor release; share the local image store at creation with `--shared-image-store` instead)
- `container cluster` is the only local-cluster command family on 1.8.0; the legacy `k8s` alias is an unknown command and must not be offered. `cluster write-config` writes kubeconfig with owner-only permissions upstream.
- Kubernetes command composition is owned by [src/services/kubernetes_builders.go](src/services/kubernetes_builders.go) (`container cluster` family: sized `--workers` specs, `--shared-image-store` and `--cni` on create); list parsing is owned by [src/services/kubernetes_parser.go](src/services/kubernetes_parser.go) (accepts both the one-row-per-cluster and `--nodes` per-node shapes)
- Create and write-config require command previews; delete requires the exact cluster name in the type-to-confirm modal; all operations honor dry-run through the shared executor

### Build Branch

- File selection starts in [src/ui/file_picker.go](src/ui/file_picker.go)
- Selected file routes into [src/ui/build.go](src/ui/build.go)
- When a new build option is needed, it usually belongs in [src/ui/build.go](src/ui/build.go) plus [src/services/build_image_builder.go](src/services/build_image_builder.go)

## Change Recipes

### Add a New Screen

1. Add a new screen constant in [src/ui/messages.go](src/ui/messages.go)
2. Add the screen state field to `AppModel` in [src/ui/app.go](src/ui/app.go)
3. Initialize it in `NewAppModel` in [src/ui/app.go](src/ui/app.go)
4. Register its init/update/view branches in [src/ui/app.go](src/ui/app.go)
5. Add the screen file under [src/ui](src/ui)
6. Add or extend tests in [src/ui/ui_flow_test.go](src/ui/ui_flow_test.go) or [src/ui/ui_additional_test.go](src/ui/ui_additional_test.go)
7. Update this file

### Add a New Container Action

1. Start in [src/ui/container_submenu.go](src/ui/container_submenu.go)
2. Decide whether the action is a direct preview/command or a dedicated screen
3. If dedicated screen, follow the new screen recipe
4. Add command builders/parsers in [src/services](src/services)
5. If the action depends on running vs stopped state, update `buildOptions()` in [src/ui/container_submenu.go](src/ui/container_submenu.go)

### Add a New Image Workflow

1. Start in [src/ui/image_list.go](src/ui/image_list.go)
2. Decide whether it is a direct action, submenu action, or multi-step screen
3. If it requires selecting a file, route through [src/ui/file_picker.go](src/ui/file_picker.go)
4. Add builders/parsers in [src/services](src/services)
5. Update tests and this map

### Add a New Build Option

1. Update form state and key handling in [src/ui/build.go](src/ui/build.go)
2. Update preview generation in [src/ui/build.go](src/ui/build.go)
3. Update command building in [src/services/build_image_builder.go](src/services/build_image_builder.go)
4. Add tests for both the builder and the UI toggle/preview path

### Add a New Daemon Capability

1. Start in [src/ui/daemon_control.go](src/ui/daemon_control.go)
2. Add or update command builders in [src/services](src/services)
3. If status shape changes, update [src/services/daemon_parser.go](src/services/daemon_parser.go)
4. Keep unknown-state fallback behavior intact unless intentionally changing it

### Change the Container Label Filter

1. Update composition/validation and its tests in [src/services/list_containers_builder.go](src/services/list_containers_builder.go) and [src/services/services_test.go](src/services/services_test.go)
2. Update input/apply/clear/refresh behavior, empty state, and key hints in [src/ui/container_list.go](src/ui/container_list.go) and its UI-flow tests
3. Keep the filter-editing quit guard in [src/ui/app.go](src/ui/app.go) aligned with `IsFilterEditing()`
4. Update this map whenever ownership or input syntax changes

### Change the Kubernetes Workflow

1. Start with [src/ui/kubernetes_cluster_list.go](src/ui/kubernetes_cluster_list.go) for list behavior or [src/ui/kubernetes_cluster_submenu.go](src/ui/kubernetes_cluster_submenu.go) for selected-cluster actions
2. Add or adjust exact CLI arguments in [src/services/kubernetes_builders.go](src/services/kubernetes_builders.go) and update its tests
3. Preserve preview/type-to-confirm behavior and dry-run compatibility for state-changing commands
4. Update [src/ui/messages.go](src/ui/messages.go), [src/ui/app.go](src/ui/app.go), UI-flow tests, and this map when screens or routes change

## Guardrails For Future Agents

- Prefer matching existing flow shapes over inventing a new navigation pattern
- Keep previews and confirmations consistent with the rest of the TUI
- Additive changes are safer than broad route reshuffles in this codebase
- If a feature can live inside an existing screen, prefer that over adding a new top-level branch
- When behavior changes, update both tests and this document so the map stays trustworthy

## Maintenance Rule

Update this file whenever one of these changes happens:

- a new screen is added or removed
- an entry key or source menu changes for an existing workflow
- ownership of a workflow moves to a different file
- a service dependency changes enough that a future editor would start in the wrong place