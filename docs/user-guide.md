# Apple Container TUI User Guide

## Overview

Apple Container TUI is a keyboard-first terminal UI for listing and filtering containers,
starting or stopping them, committing filesystems to images, exporting stopped containers, managing Apple Container 1.8.0
machines, pulling images, building from Containerfiles, browsing runtime registries, and managing the
Apple Container daemon. It also manages local Apple Container Kubernetes clusters. Every state-changing action shows a command preview before execution, with optional dry-run mode for safe practice; destructive actions require type-to-confirm.

## Prerequisites

- macOS 27.x on Apple Silicon
- Apple Container CLI 1.8.0 installed and in PATH
- Go 1.24+ if building from source

Verify the CLI is available:

```bash
container system version
```

Machine workflows require the Apple Container service to be running:

```bash
container system start
```

## Installation

Build from source:

```bash
go mod download
go build -o actui ./cmd/actui
```

CI produces the release artifact as the macOS Apple Silicon binary `actui-darwin-arm64` (`GOOS=darwin GOARCH=arm64`) in the `Build Binary` workflow.

For CI trigger behavior, artifact retention, and troubleshooting, see `docs/binary-build-automation.md`.

## Run

```bash
./actui
```

Dry-run mode (preview only, no execution):

```bash
./actui --dry-run
```

## Navigation

Main keys:

- `up/down` or `j/k` to move
- `enter` to open submenu on selected item
- `q` to quit
- `?` for help

## Workflow: List and Start/Stop Containers

1. Launch `./actui`
2. Use arrow keys to select a container
3. Press `enter` to open the container submenu
4. Choose `Start container`, `Stop container`, `Tail container log`, `Enter container`, `Export container` (when the container is stopped), or `Commit container` (any state)
5. For commit, enter an image reference (e.g. `my-app:latest`) and confirm the `container commit <id> <reference>` preview
6. Confirm command previews where applicable

ASCII screenshot:

```
+------------------------------------------------------+
| Containers                                           |
|                                                      |
| > web-api [stopped] nginx:latest                     |
|   worker  [running] alpine:latest                    |
|                                                      |
| Keys: up/down, enter=submenu, s=start, t=stop, ...   |
|                                                      |
| Command Preview                                      |
|                                                      |
| container start web-api                              |
|                                                      |
| Confirm (y/n)                                        |
+------------------------------------------------------+
```

## Workflow: Filter Containers by Label

1. Press `f` from the container list to open the inline filter input.
2. Enter one or more label criteria separated by spaces: a bare `key` matches containers that have that label, and `key=value` matches an exact literal value. Multiple criteria combine with AND using repeatable `--label` flags.
3. Press `enter` to apply the filter. The active filter appears above the list, survives refresh (`r`), and `esc` cancels edits. Press `f` and clear the field (or press `enter` with an empty field) to restore the full list.
4. Invalid criteria such as an empty key are rejected with a readable message before any command runs. A filter with no matches shows an empty-state message and keeps the clear-filter route available.
5. Actions such as start, stop, delete, or the submenu always operate only on the selected visible container.

## Workflow: Image Management (List, Pull, Build, Prune)

1. Press `i` from the main screen to open image list
2. Press `p` to pull, `g` to view runtime registries, `b` to build, or `n` to prune unused images
3. For prune, type `prune` to confirm
4. Image list refreshes automatically after operations
5. On Apple Container 1.8.0, unreadable images are reported as warnings and omitted by the CLI; actui keeps the readable images visible and shows the warning without treating the listing as failed

ASCII screenshot:

```
+------------------------------------------------------+
| Images                                               |
|                                                      |
| > ubuntu                     latest   sha256:abc...  |
|   alpine                     latest   sha256:def...  |
|                                                      |
| Keys: up/down, enter=submenu, p=pull, g=registries, b=build, n=prune |
|                                                      |
| Command Preview                                      |
|                                                      |
| container image list                                 |
|                                                      |
| Confirm (y/n)                                        |
+------------------------------------------------------+
```

## Workflow: Image Inspect/Delete

1. Open image list with `i`
2. Select image and press `enter`
3. Choose `Inspect image` to view metadata or `Delete image` to remove it
4. For delete, type `delete` to confirm

## Workflow: Browse Registries

1. Press `i` from the main screen to open the image list
2. Press `g` to open the Registries screen
3. Review runtime-managed registry entries by hostname and username
4. Press `r` to refresh or `esc` to return to the image list

The Registries screen reads Apple Container 1.8.0 JSON output, including `name`, `username`, `creationDate`, and `modificationDate` fields.

## Workflow: Manage Container Machines

1. Press `M` from the main container list to open container machines
2. Use arrow keys to select a machine
3. Press `enter` to open the machine submenu
4. Press `c` from the machine list to create a new machine from an image reference, optionally setting CPUs, memory (`8G`), and home-mount mode (`rw`, `ro`, or `none`)
5. Choose `Inspect machine`, `View machine logs`, `Start machine`, `Stop machine`, `Edit resources`, `Set as default`, or `Delete machine`
6. Review command previews before create, start, stop, set-default, and resource edits; type the machine name to confirm delete

ASCII screenshot:

```
+------------------------------------------------------+
| Container Machines                                   |
|                                                      |
| > dev        running   alpine:latest        yes      |
|   ubuntu     stopped   local/ubuntu:latest           |
|                                                      |
| Keys: up/down, enter=submenu, c=create, r=refresh, esc=containers |
+------------------------------------------------------+
```

Resource edits update CPUs, memory, and home mount (`rw`, `ro`, or `none`). Changes take effect after the next stop and restart.

Machine listing reads `container machine list --format json` (`status` field and numeric byte memory values). Machine creation maps to `container machine create <image> [--name <name>] [--cpus <n>] [--memory <size>] [--home-mount <ro|rw|none>]`.

## Workflow: Manage Local Kubernetes Clusters

1. Press `k` from the main container list to open local Kubernetes clusters.
2. Press `r` to refresh, `c` to create a cluster, `N` to toggle between the one-row-per-cluster summary and the per-node (`--nodes`) detail, or `enter` on a cluster to open its action menu.
3. The action menu supports refresh, write-config, delete, and create — there is no cluster start action and no load-image action on Apple Container 1.8.0 (restart a stopped node by deleting the cluster and creating it again; share the local image store at creation so nodes pull local images directly). The underlying commands are `container cluster list`, `container cluster list --nodes`, `container cluster create`, `container cluster write-config`, and `container cluster delete`. The legacy `k8s` alias is not a valid command on 1.8.0; `container cluster` is the only local-cluster command family, and `cluster write-config` writes kubeconfig with owner-only permissions.
4. Cluster creation supports sized worker nodes (`--workers count=<n>,cpus=<n>,memory=<size>`, repeatable for multiple groups; a bare count also works), the shared image store (`--shared-image-store`), a CNI manifest path or `NONE` (`--cni`), CPUs, memory, remove-on-stop, and a node image.
5. Create and write-config show a command preview before execution. For delete, type the exact cluster name; `esc` cancels and returns safely.
6. Run `./actui --dry-run` to inspect commands without changing local clusters.

The cluster list presents an empty-state message when no local clusters exist. If `container cluster list` fails, it displays the error and keeps `r` for retry and `esc` to return to the container list.

## Workflow: Export a Stopped Container

1. Select a stopped container and press `enter`
2. Choose `Export container`
3. Enter a destination directory
4. Review the export preview: `container commit <container-id> <generated-image>` followed by `container image save --output <archive-path> <generated-image>`
5. Confirm to create an OCI tar archive in the selected directory
6. If the computed archive path already exists, the preview identifies the overwrite and requires explicit confirmation; cancel leaves the existing file untouched. A directory at the computed archive path is rejected before execution.
7. After success, choose whether to delete the temporary exported image (`container image rm <generated-image>`) after the archive is written

## Workflow: Build from Containerfile/Dockerfile

1. Press `i` from the main screen, then `b` in image list
2. Select a build file in the file picker
3. Enter a tag
4. Leave `Pull latest base images` enabled or toggle it with `p`
5. Confirm the preview to build

ASCII screenshot:

```
+------------------------------------------------------+
| Build Image                                          |
|                                                      |
| File: ./Containerfile                                |
| Tag: my-app:latest                                   |
| [x] Pull latest base images                          |
|                                                      |
| Progress: [========                     ]            |
|                                                      |
| Command Preview                                      |
|                                                      |
| container build --pull -t my-app:latest -f ./Containerfile . |
|                                                      |
| Confirm (y/n)                                        |
+------------------------------------------------------+
```

## Workflow: Delete a Stopped Container

1. Select a stopped container
2. Press `d`
3. Type the exact name/ID to confirm

ASCII screenshot:

```
+------------------------------------------------------+
| Delete Container                                     |
|                                                      |
| Command: container delete web-api                    |
| Confirm by typing: web-api                           |
|                                                      |
| Type to confirm: web-api                             |
|                                                      |
| Press enter to confirm, esc to cancel                |
+------------------------------------------------------+
```

## Workflow: Start/Stop the Daemon

1. Press `m` for daemon management
2. Review the structured daemon state as `running`, `stopped`, or `unknown`
3. Press `s` to start or `t` to stop
4. Confirm in the yes/no prompt

ASCII screenshot:

```
+------------------------------------------------------+
| Daemon Control                                       |
|                                                      |
| Status: stopped                                      |
|                                                      |
| Actions:                                             |
|   s - start daemon                                   |
|   t - stop daemon (!)                                |
|                                                      |
| Confirm (y/n)                                        |
+------------------------------------------------------+
```

## Configuration

Config is read from:

- `~/.config/actui/config`
- `~/Library/Application Support/actui/config`

Writes go to:

- `~/Library/Application Support/actui/config`

Example TOML:

```toml
default_build_file = "Containerfile"
confirm_destructive_actions = true
theme_mode = "auto"
refresh_on_focus = false
log_retention_days = 7
```

Logs are stored at:

- `~/Library/Application Support/actui/command.log`

## Troubleshooting

- "apple container CLI not found" -> install from https://github.com/apple/container
- "daemon is not running" -> open Daemon screen and start it
- "daemon status unknown" -> refresh the daemon screen; if it persists, inspect `container system status --format json` directly
- Build errors -> ensure a Containerfile or Dockerfile exists in the chosen folder
- Image list warning -> Apple Container 1.8.0 omitted unreadable images; readable entries remain usable
- Export errors -> confirm the destination directory exists and is writable, and that the computed archive path is not a directory
- Permission errors -> confirm your user can run the CLI commands without sudo

## Help Screen

Press `?` from any screen to review shortcuts and paths.

## Version Output

Run `./actui --version` to identify the build. Source builds report `actui version dev`. Published binaries receive their GitHub release tag without the leading `v`, so a `v0.1.13` release reports `actui version 0.1.13`.
