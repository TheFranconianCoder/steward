# AGENTS.md: Steward

## Stack

- **Language**: Go 1.27, Wails v3 desktop app with Svelte 5 frontend
- **Desktop**: sibling Wails fork via `replace github.com/wailsapp/wails/v3 => ../wails/v3`, purego backend (`production,purego,nofakecgo` tags)
- **Frontend**: Vite, Svelte, Tool Roll (released dependency pinned to `github:TheFranconianCoder/tool-roll#v0.7.0`; Vite `serve` aliases the sibling `../tool-roll` checkout), Wails TypeScript bindings generated into `frontend/bindings`
- **Package manager**: mise manages tools Steward supervises; Steward itself is installed and updated from GitHub Releases only
- **Embedding**: `internal/infrastructure/web` embeds the built frontend from `internal/infrastructure/web/dist` plus tray/app icons from `internal/infrastructure/web/assets`

## Commands

| Command | Purpose |
| --- | --- |
| `task build` | Generate bindings, build frontend into `internal/infrastructure/web/dist`, build `bin/steward` from `./cmd/steward` |
| `task run` | Build and run `bin/steward --foreground` |
| `task generate:bindings` | Regenerate `frontend/bindings` from the Wails controller (`./cmd/steward` pattern) |
| `task check` | Full gate: generate bindings, `gofumpt` format check, `golangci-lint`, `go vet`, Go tests, frontend `svelte-check --fail-on-warnings` |
| `task format:go` / `task format:check` | Format Go code with `gofumpt` / verify formatting |
| `task lint:go` | Run `golangci-lint` |
| `task lint-fix:go` / `task lint:go:fix` | `go mod tidy` + `go get -u ./...` + `golangci-lint run --fix` |
| `task modernize` | Run `go fix` with the Wails purego build tags |
| `task test:go` | Go tests with the purego build tags |
| `task web:check` | Frontend `svelte-check` |
| `task audit` | Supply-chain scan: `syft` SBOM, `grype` vulnerabilities, `grant` licenses |
| `task hooks` | Install lefthook Git hooks |
| `task build:windows` / `task package:linux` / `task package:macos:zip` / `task release:checksums` | Release packaging |
| `go test -tags "production,purego,nofakecgo" ./...` | Run Go tests with Wails purego tags |
| `cd frontend && pnpm lint && pnpm build` | Frontend typecheck and Vite build |

## Structure and Dependency Rules

- Follow `docs/architecture.md` and `docs/adr/0001-clean-architecture-feature-modules.md`.
- **Concrete features** (`internal/features/*`): `appconfig`, `environment`, `mise`, `miseconfig`, `portier`, `updates`. Each feature owns its entities, use cases, incoming models, and any outgoing ports it needs. Features are flat and isolated: they import only their own package and the Go standard library, never another feature, adapters, infrastructure, app, or third-party modules.
- **No central application/use-case or orchestration package.** If a feature needs something from another feature, it defines an interface (port) for exactly what it needs. The origin of that data is irrelevant to the feature. A concrete adapter injected at the composition root implements the port and knows the source and target types to translate between them.
- **Interface Adapters** (`internal/adapters/*`):
  - `controller/wails`: Wails-bound `StewardService`; maps view-model requests to feature use cases, holds UI operation locks, and delegates response shaping to the presenter. For actions returning a snapshot (register tool in Portier, install self-update), the controller calls the owning feature use case and then fetches the refreshed snapshot from `mise`; the presenter composes the view model. Trivial UI-only actions such as opening an external URL use a narrow injected browser port.
  - `presenter/wails`: view models with JSON tags and mapping from feature results.
  - `gateway/*`: filesystem, CLI, GitHub, system, GUI-event, Wails-updater, and feature-bridge gateways. Bridge gateways in `gateway/feature/` implement ports declared by consuming features and translate boundary types. An adapter may source data from another feature or from a shared gateway such as `misecli`; the consuming feature never knows.
- **Infrastructure** (`internal/infrastructure/*`): the Clean Architecture outer ring ("Frameworks & Drivers"): `desktop` (Wails GUI process, child-process supervisor, macOS reopen, AppUserModelID, terminal detach, Linux desktop entry, local `window.json` maximized-state persistence), `web` (embedded frontend and icons), `ipc`, `autostart`, `openurl`, `paths`, `runner`, `atomicfile`. Infrastructure must not import features, adapters, or app packages.
- **Composition Root** (`cmd/steward`, `internal/app`): the only packages that wire concrete features, use cases, adapters, and infrastructure together. `internal/app` also owns tray lifecycle/startup; it is not an architecture layer.
- Feature entities and result models carry no JSON/YAML/TOML or Wails serialization tags. Adapters/gateways own external and persisted formats and map them explicitly at the boundary.
- `internal/app/architecture_test.go` enforces that all feature packages import only the standard library. Add ports/adapters instead of weakening it.

## mise Update Quirks

- `mise outdated` defaults to a 24h `minimum_release_age` and can read the lagging `mise-versions.jdx.dev` mirror. Manual checks bypass the local cache for the full list and query upstream directly only for `minimum_release_age_excludes` tools; querying every tool upstream can exceed request timeouts and hit GitHub API limits. Do not override `MISE_MINIMUM_RELEASE_AGE` because release-age exclusions belong in mise config.
- Update checks must build the package snapshot with a fresh context and timeout after the check finishes; reusing an expired check context leaves the tool list empty.
- Steward resolves one GitHub token via `mise token github --raw`, falling back to `gh auth token` and then environment variables. Every mise invocation receives it as `MISE_GITHUB_TOKEN` and `GITHUB_TOKEN`, so both mise updates and Steward's own release/tag checks avoid mise's unauthenticated GitHub API rate limit.
- Update and check errors shown to the user are compact summaries (with a dedicated GitHub rate-limit hint), not raw `mise` output. Full logs stay out of the UI.
- Tool update checks and Steward self-update checks stay independent: `mise.CheckUpdates`/`updates.CheckTools` update mise tools only and `PackageSnapshot.UpdateCount` counts managed tool updates, while `StewardService.CheckSelfUpdate` checks the GitHub release and self-update state carries its own `LastCheck`/`LastError`. The Settings icon shows the accent marker when `Self.Available` is true; Settings owns the self-update Check now trigger rather than the Updates view.
- A flattened string in an array setting such as `minimum_release_age_excludes` makes mise reject the config. Normalize legacy values on load and run `ListFiles()` at startup so checks and upgrades never see the broken file.
- BurntSushi quotes map keys that contain dots. Dotted mise settings such as `github.credential_command` must be expanded into nested tables (`[settings.github]`) on load and save; otherwise mise ignores the quoted key as a literal unknown key instead of reading the setting.
- Mise TOML output uses `encodeTOML`: BurntSushi's encoder defaults to two-space indentation and omits blank lines before nested tables, so indentation is cleared and every table header gets a preceding blank line.
- mise config settings support kinds `string`, `bool`, `number`, `array`, and `object`. Array/object values are edited as inline TOML and parsed in the filesystem gateway with BurntSushi because the feature package may only import the standard library.

## Quality Gates

- All quality tool versions are pinned in `mise.toml` (`gofumpt`, `golangci-lint`, `lefthook`, `syft`, `grype`, `grant`).
- Go formatting is `gofumpt` (`task format:go`); `task format:check` must be clean.
- Go linting is `golangci-lint` with `.golangci.yml` and the Wails `production,purego,nofakecgo` build tags; do not weaken linters to silence findings. Use `//nolint:<linter> // reason` only for genuinely deliberate cases.
- `nlreturn` is enabled: put a blank line before `return` (and branch) statements that follow other statements in a block.
- Supply-chain policy lives in `.grype.yaml` (fail on high and critical; ignore rules must name the advisory and a concrete reason) and `.grant.yaml` (license allowlist; fonts are OFL-1.1). Run `task audit` after dependency changes.
- `lefthook.yml` runs formatting, linting, frontend checks and audit on pre-commit and `task check` on pre-push. Install hooks with `task hooks`.
- `task check` is the definition of done before handing work back.

## Conventions

- Keep existing behavior when refactoring; preserve error messages and UI binding shapes unless intentionally changing them.
- Generated Wails bindings (`frontend/bindings`) come from `task generate:bindings`; update `frontend/src/lib/api.ts` and `frontend/src/lib/models.ts` if generated paths or exported model names change.
- `StewardService` is bound via `application.NewService(controller)` in `internal/app/gui.go` so Wails binding generation can discover it. Keep that registration static and concrete; passing the controller through an `any`/interface breaks binding generation.
- All repository artifacts are American English. No commits or pushes unless asked.
- Releases follow `.opencode/skills/wails-release/SKILL.md`: publish from clean, pushed `main` with the packaging tasks for both architectures, upload the six assets from `bin/` to the GitHub release, and tag the released commit.
- Never overwrite unrelated work in `../wails/v3` or `../tool-roll`.
