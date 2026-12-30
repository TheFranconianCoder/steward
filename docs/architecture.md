# Steward Architecture

Steward is a local-first desktop package manager for mise with optional Portier awareness. The Go backend follows Clean Architecture with isolated concrete features, ports declared by consuming features, injected translating adapters, and a single composition root. The exact process split, stdio protocol, IPC boundary, and development flow are documented in [Process model and communication](process-model.md).

## Layer Mapping

| Clean Architecture ring | Steward packages |
| --- | --- |
| Entities | entities in `internal/features/*/entity.go` |
| Use Cases | use cases in `internal/features/*/usecase.go` |
| Interface Adapters | `internal/adapters/controller/wails`, `internal/adapters/presenter/wails`, `internal/adapters/gateway/*` |
| Frameworks & Drivers | `internal/infrastructure/*` |
| Composition Root (not a layer) | `cmd/steward`, `internal/app` |

There is no central application, orchestration, or artificial `packages` use-case package. Every feature owns its use cases. When a feature needs data or behavior from elsewhere, it defines an interface for exactly what it needs; the origin does not matter. A concrete adapter injected at the composition root implements the port and translates source and target types.

## Dependencies

```text
Infrastructure (internal/infrastructure)
        |
Adapters (internal/adapters)
        |
Use Cases (internal/features/*/usecase.go)
        |
Entities (internal/features/*/entity.go)
```

Source dependencies point inward only. Entities and use cases never know about Wails, YAML/TOML/JSON serialization, HTTP, subprocesses, file paths, or UI types. `internal/app/architecture_test.go` enforces that feature packages import only their own package and the Go standard library.

## Concrete Features

Each feature is a flat vertical slice with `entity.go`, `boundaries.go`, and `usecase.go`:

- `internal/features/appconfig`: Steward's own `Config`, validation, persistence, and an `AutoStart` port applied when saving.
- `internal/features/environment`: Steward runtime environment summary (`GetAppInfo`) and mise installation (`InstallMise`). Ports: `Mise`, `Portier`, `Updates`, `Host`.
- `internal/features/mise`: mise installation/version/CLI operations, global tool records, outdated tools, package snapshots (with `UpdateCount` covering managed tool updates only), tool upgrades, and Portier re-registration after tool updates. Ports include `CLI`, `Updates`, `Portier`, `Notifier`.
- `internal/features/miseconfig`: local mise TOML config model, validation, and file use cases.
- `internal/features/portier`: Portier config, app manifests, runtime status, install/control/open, native tool probing, and registering mise tools as Portier apps. Ports include `ConfigRepository`, `CLI`, `ToolResolver`, `Browser`, `CommandExecutor`, `Host`.
- `internal/features/updates`: cached update state, independent mise tool and Steward release checks with separate `LastCheck`/`LastError` metadata, version comparison, and self-update installation. Ports include `ToolUpdateSource`, `ReleaseChecker`, `VersionVerifier`, `StateRepository`, `SelfInstaller`, `ReopenMarker`, `SelfUpdateNotifier`, `TrayEnvironment`.

Feature entities and result models carry no serialization tags. Persistence and external wire shapes belong to adapters/gateways.

## Ports and Injected Adapters

Different features need pieces of each other, but no feature imports another. Each consuming feature declares the port it needs; adapters in `internal/adapters/gateway/feature/` implement the port and translate types:

- `mise` needs update state and Portier app indices -> `mise.Updates` implemented by `UpdatesForMise` (translates from `updates`), `mise.Portier` implemented by `PortierForMise` (translates from `portier`).
- `environment` needs mise facts and installer, Portier runtime info, and release verification -> `MiseForEnvironment`, `PortierForEnvironment`, `UpdatesForEnvironment`.
- `updates` needs outdated tools from mise -> `updates.ToolUpdateSource` implemented by `MiseForUpdates`, which translates from the mise CLI gateway directly.
- `portier` needs mise tool lookup/global installation -> `portier.ToolResolver` implemented by `MiseForPortier`, which translates from the mise CLI gateway directly.

The origin of data is an adapter detail. For example `updates` does not care whether outdated tools come from another feature use case or from the mise CLI; it only knows its `ToolUpdateSource` port. `mise` does not care whether update state comes from the `updates` feature; it only knows its `Updates` port.

## Interface Adapters

- **Controller** (`internal/adapters/controller/wails`): the Wails-bound `StewardService`. It maps view-model requests to feature use-case calls, serializes long-running operations with its operation/config locks, and delegates response shaping to the presenter. For self-update and Portier tool registration it calls the owning feature use case and then fetches the refreshed package snapshot from `mise`; the presenter composes the view model. Trivial UI actions such as opening an external http(s) URL use a narrow injected browser port.
- **Presenter** (`internal/adapters/presenter/wails`): view-model structs with JSON tags and mapping functions from feature results to UI shapes.
- **Gateways** (`internal/adapters/gateway/...`):
  - `filesystem`: Steward config, mise TOML configs, Portier YAML config/manifests, update state JSON
  - `misecli`: mise subprocess invocation and JSON decoding
  - `portiercli`: Portier subprocess invocation, status decoding, registration helpers
  - `github`: GitHub release and tag verification
  - `feature`: ports declared by features implemented with translated feature or CLI source types
  - `system`: environment facts, command runner, browser, autostart, reopen marker
  - `gui`: stdio event notifier for the tray supervisor
  - `wailsupdater`: Wails native updater adapter

## Infrastructure: the "Frameworks & Drivers" Ring

`internal/infrastructure/*` is the Clean Architecture outer ring, often called **Frameworks & Drivers**. In code it is named `infrastructure` because it contains both concrete frameworks and platform mechanics:

- `desktop`: Wails GUI process configuration and stdio commands, GUI child-process supervision, macOS reopen handling, AppUserModelID, terminal detach, Linux desktop entry
- `web`: embedded built frontend and app/tray icons
- `ipc`: Unix socket / Windows named pipe single-instance endpoint
- `autostart`: OS login autostart registration
- `openurl`: default-browser URL opening
- `paths`: per-user config/state paths and resolved executable path
- `runner`: `os/exec` wrapper
- `atomicfile`: atomic file replacement

Infrastructure packages know only the Go standard library, third-party libraries, and OS APIs. They must not import features, adapters, or `internal/app`.

## Composition Root

- `cmd/steward/main.go` handles Wails updater helper mode, platform setup, flags (`--gui`, `--foreground`, `--version`), IPC wake-up, terminal detach, and delegates to `internal/app`.
- `internal/app` wires all concrete features, use cases, adapters, and infrastructure (`wire.go`) and starts either the tray supervisor (`tray.go`) or the GUI process (`gui.go`). The tray supervisor owns the systray icon, single-instance IPC endpoint, update loop, desktop/autostart integration, and the single GUI child.

The tray and GUI communicate over stdio: the tray sends `focus` and `refresh`; the GUI writes JSON event lines (`updates`, `updater-restarting`, `updater-restart-failed`). Updating Steward uses Wails' native updater helper in `WindowNone` mode; the tray closes IPC before the relaunch and consumes the reopen marker after it.

## Dependency Directions

```text
cmd/steward
  -> internal/app
       -> internal/features/* -> (own entities/ports only)
       -> internal/adapters/* -> feature ports
       -> internal/infrastructure/*
internal/adapters/controller/wails -> feature use cases + presenter
internal/adapters/presenter/wails   -> feature entities/use-case results
internal/adapters/gateway/*         -> feature ports + infrastructure
internal/infrastructure/*           -> stdlib/third-party only
internal/features/*                 -> stdlib only (own package)
```

## Testing

- Feature tests cover entity invariants and use cases with in-package fakes.
- Gateway tests cover TOML/YAML/JSON persistence, CLI parsing, and GitHub metadata mapping.
- Mise package workflow tests cover snapshot merging and Portier annotations.
- Controller tests verify reads do not block behind long-running operations.
- `internal/app/architecture_test.go` rejects any feature import outside the standard library.
