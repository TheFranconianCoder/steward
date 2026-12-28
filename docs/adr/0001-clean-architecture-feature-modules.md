# 1. Clean Architecture with isolated feature modules

- Status: Accepted
- Date: 2026-12-26

## Context

Steward started as a single root `main` package mixing entrypoint, tray lifecycle, Wails composition, RPC adapter, and use cases, with large mixed feature packages (`miseconfig`, `portier`, `updater`) that directly imported each other and infrastructure. The codebase needed explicit Clean Architecture boundaries without introducing a generic shared kernel or extra orchestration layer.

## Decision

- Adopt Clean Architecture vocabulary and layer direction: Entities, Use Cases, Interface Adapters (Controller, Presenter, Gateways), Frameworks & Drivers, Composition Root.
- Organize Entities and Use Cases into concrete feature packages under `internal/features/<name>` (`appconfig`, `environment`, `mise`, `miseconfig`, `portier`, `updates`). A feature has its own entities, outgoing boundary ports, and result models, and imports only its own package and the Go standard library.
- No central application, orchestration, or artificial `packages` use-case package. If a feature needs something from outside, it declares an interface for what it needs; the origin is irrelevant. A concrete adapter injected at the composition root implements the port and translates source and target types. Adapters may source data from another feature or from a shared infrastructure gateway such as misecli.
- Name the Interface Adapters directory `internal/adapters` (Controller, Presenter, Gateways).
- Name the Frameworks & Drivers directory `internal/infrastructure`: it holds concrete frameworks, OS integration, processes, and embedded web assets with no knowledge of features or adapters.
- Keep Wails controllers and presenters outside features in `internal/adapters/controller/wails` and `internal/adapters/presenter/wails`.
- Keep serialization formats out of feature entities/results; adapters/gateways own persisted/external shapes and map them at the boundary.
- Wire everything only in `cmd/steward` + `internal/app`. Enforce the dependency rule with `internal/app/architecture_test.go`.

## Consequences

- Every boundary translation is explicit; changing a feature entity does not leak into other features.
- Each feature defines only the ports it needs and does not care about collaborators' origins. Features stay isolated and independently testable.
- Adapters carry the mapping code between source and target types; controllers may compose a view model from a command result and a refreshed read model without an artificial orchestration feature.
- `infrastructure` communicates the outer technical ring more clearly than `frameworks` as a directory name while still implementing Clean Architecture's Frameworks & Drivers layer.
- Wails binding generation depends on a static `application.NewService(controller)` in `internal/app/gui.go`; moving that registration behind an interface breaks bindings.
