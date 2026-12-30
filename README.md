# Steward

A local-first desktop package manager for [mise](https://mise.jdx.dev), with optional Portier awareness.

Steward runs as a lightweight tray supervisor and opens its Wails GUI in a separate child process on demand. The tray process avoids loading GTK/WebKit by using the patched purego backend in the sibling Wails fork.

## Features

- **mise package manager** — lists global tools with name and status filters, detects missing tools and updates with `mise outdated --bump` (including exact pinned versions), and upgrades one tool or all global tools through mise with `--bump`.
- **mise config editor** — structured UI for local `config.toml` and `conf.d/*.toml` files only. Edits tools (including object form with `asset_pattern`), `[env]`, `[settings]` and `[tool_alias]` without hand-editing TOML. Unknown sections and extra tool options are preserved on save.
- **Automatic update check** — the tray checks mise tool updates and Steward releases every 6 hours and marks its tray icon when updates are available. The Updates view counts managed mise tool updates only.
- **Self update** — GitHub Releases are checked every 6 hours and on demand from **Settings**. When a Steward update is available the topbar Settings icon shows an accent dot; the GUI updates itself through Wails' native updater (`app.Updater` with the GitHub provider), verifies the release checksum, swaps the binary or macOS `.app` bundle in place, and relaunches Steward. Steward is distributed only through GitHub Releases; installing Steward itself through mise is not supported.
- **Launcher and single instance** — the tray owns a per-user control endpoint (Unix socket on Linux/macOS, named pipe on Windows). Starting Steward again without arguments wakes a running tray and opens or focuses the GUI. Without a tray, normal startup rules apply: the GUI opens on first run, when `open_gui_on_start = true`, or after an internal update restart; otherwise only the tray appears. The Linux desktop entry is written when the tray starts, not only when the GUI opens. Launchers and autostart entries point at the resolved executable path of the installed binary. Windows sets an explicit AppUserModelID and embeds the icon and manifest in the `.exe` so the GUI child groups with the pinned app icon.
- **Portier** — shows daemon/app status, opens apps through their stable loopback URL, edits `config.yaml` and app manifests under `apps/*.yaml`, and offers installation through mise's github backend when Portier is absent.
- **Steward config** — `~/.config/steward/config.toml`. Without a config file the GUI opens on first start and a default config is created. Includes `auto_start` to register Steward for login autostart.
- **Navigation history** — the mouse back and forward buttons move through visited views and open dialogs; unsaved mise or Portier changes prompt before a page is left.
- **Tool Roll UI** — the frontend is built with the released `tool-roll` package (pinned to `v0.8.1`), including its Inter Variable and Fira Code typography loaded through Tool Roll's stylesheet. App text is non-selectable by default; add Tool Roll's `tr-selectable` class to copyable regions (inputs stay selectable automatically). Native browser alerts/dialogs are forbidden; confirmations use Tool Roll `ConfirmDialog` and feedback uses `Alert`/`toast`. Badges follow Tool Roll's semantic style definition (see Tool Roll README): sans uppercase for status/classification labels, mono only for literal identifiers/versions, and fixed tone meanings for neutral, integration, success, warning, danger, and pending-action states. Plain versions/paths stay `tr-mono` text, not badges.

## Requirements

- Go 1.27+
- Node 26+ and pnpm 11+
- A checkout of the patched Wails fork at `../wails/v3` (branch `feat/lazy-linux-purego`), referenced by `replace` in `go.mod`
- `mise` (Steward offers the official installer when it is missing)
- Portier is optional
- Quality tools are pinned in `mise.toml`: `gofumpt`, `golangci-lint`, `lefthook`, `syft`, `grype`, and `grant`. Run `mise install` once to provision them.

## Build and run

```bash
task generate:bindings  # regenerate frontend/bindings from the Go services
task build        # generates bindings, builds frontend, then bin/steward with production,purego,nofakecgo
./bin/steward     # tray mode; wakes a running tray or starts according to the config
./bin/steward --gui
task package:linux  # bin/steward-linux-amd64 (override with GOARCH=arm64)
task build:windows  # bin/steward-windows-amd64.exe with embedded icon + manifest (override with GOARCH=arm64)
task package:macos:zip  # bin/Steward.app + bin/steward-darwin-universal.zip
task release:checksums  # bin/SHA256SUMS for the release artifacts in bin/
```

Windows embedding uses a temporary `.syso` generated during `build:windows`; it is linked into the `.exe` and not distributed separately. `package:macos:zip` writes `Info.plist` and `icons.icns` into `Steward.app` and archives that single top-level bundle for the Wails updater.

`nofakecgo` prevents a duplicate `_cgo_init` link error on macOS, where `gogpu/systray` uses `goffi`'s fakecgo runtime alongside Wails' purego runtime.

Without Task installed:

```bash
cd frontend && pnpm install && pnpm build && cd ..
CGO_ENABLED=0 go build -tags "production,purego,nofakecgo" -trimpath -buildvcs=false \
  -ldflags="-w -s -X main.Version=0.2.5" -o bin/steward ./cmd/steward
```

### Development with hot reload

```bash
wails3 dev
# or: task dev
```

`wails3 dev` uses `build/config.yml`, builds `bin/steward` without the `production` tag so the Wails dev asset proxy talks to the Vite dev server, and runs the GUI directly (`bin/steward --gui`). Frontend changes hot-reload through Vite; Go changes rebuild and restart the GUI. The official `wails3` CLI (v3.2.0) defaults to CGO on Linux/macOS, so `mise.toml` sets `WAILS_PUREGO=1` to opt into the purego backend and have `wails3 build/package/dev` inject the `purego` build tag; `CGO_ENABLED=0` keeps direct `go build`/`go test` commands CGO-free as well (those still need the explicit `purego` tag, which the Taskfile passes). Production builds pin `github:TheFranconianCoder/tool-roll#v0.8.1`; Vite `serve` aliases the sibling `../tool-roll` checkout so local Tool Roll changes are picked up immediately during development. Run `task build` to restore the production binary afterwards.

## Installation

Steward is installed manually from a GitHub Release. mise is only used to manage the tools Steward supervises; installing or updating **Steward itself** through mise is not supported.

Release assets are named so the Wails GitHub updater can select the right file for the running platform:

| Platform | Release asset | Recommended install location |
| --- | --- | --- |
| Linux | `steward-linux-amd64` (or `steward-linux-arm64`) | `~/.local/bin/steward` |
| Windows | `steward-windows-amd64.exe` (or `steward-windows-arm64.exe`) | `%LOCALAPPDATA%\Programs\Steward\Steward.exe` |
| macOS | `steward-darwin-universal.zip` (contains `Steward.app`) | `/Applications/Steward.app`, or `~/Applications/Steward.app` without admin write access |

### Linux

1. Download `steward-linux-<arch>` and place it at `~/.local/bin/steward` (ensure `~/.local/bin` is on `PATH`, or use `/usr/local/bin/steward`).
2. `chmod +x ~/.local/bin/steward` and run `steward` once.
3. The tray start writes the desktop entry and icon under `~/.local/share/` and applies autostart according to `config.toml`. The first run opens the GUI and writes the default config.
4. Keep the binary in a directory writable by your user; the in-app updater stages the replacement beside the executable.

When started from an interactive terminal, `steward` detaches the tray supervisor into its own session and returns the prompt immediately; logs go to `~/.local/state/steward/steward.log`. Use `steward --foreground` to keep the tray attached to the terminal for debugging. Desktop/autostart launches are never detached again.

### Windows

1. Download `steward-windows-<arch>.exe` and place it at `%LOCALAPPDATA%\Programs\Steward\Steward.exe` (create the folder if needed).
2. Run it once. The `.exe` already has the icon and manifest embedded, and sets the AppUserModelID for taskbar grouping.
3. Pin the running GUI window to the taskbar if desired. Autostart uses the same executable path.
4. Avoid installing into `%ProgramFiles%` unless you run with elevated permissions; the updater needs write access to the installation directory.

### macOS

1. Download `steward-darwin-universal.zip`, unzip it, and move `Steward.app` to `/Applications` (or `~/Applications` if you do not have write permission there).
2. Launch `Steward.app` once. The first run opens the GUI; the tray process runs as an accessory app and only the GUI child gets a Dock icon.
3. Keep the bundle in a directory writable by your user: the updater stages and swaps the `.app` bundle beside the installed one. `~/Applications` is the safest choice on managed Macs.
4. Release builds are ad-hoc signed locally; distribution outside your own machine still needs Apple code signing and notarization to avoid Gatekeeper warnings.

If you move an installed binary or `.app` after the first run, launch it once from the new location so the Linux desktop entry, autostart entry, and Windows Run key are refreshed.

### Uninstalling

Quit Steward from the tray menu first. Remove the platform integration and the installed binary as shown below; the lines for the config and state directories are optional and reset Steward completely. If you use `STEWARD_CONFIG_DIR`, `STEWARD_STATE_DIR`, or custom `XDG_*` directories, adjust the paths accordingly.

#### Linux

```bash
rm -f "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/io.github.thefranconiancoder.steward.desktop"
rm -f "${XDG_DATA_HOME:-$HOME/.local/share}/applications/io.github.thefranconiancoder.steward.desktop"
rm -f "${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/512x512/apps/io.github.thefranconiancoder.steward.png"
rm -f "$HOME/.local/bin/steward"
# Optional: config and cached update state
rm -rf "${STEWARD_CONFIG_DIR:-${XDG_CONFIG_HOME:-$HOME/.config}/steward}"
rm -rf "${STEWARD_STATE_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}/steward}"
```

Adjust the binary path if you installed Steward to `/usr/local/bin/steward` or another location.

#### Windows

```bat
reg delete "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /v Steward /f
rmdir /s /q "%LOCALAPPDATA%\Programs\Steward"
rem Optional: config and cached update state
rmdir /s /q "%APPDATA%\steward"
rmdir /s /q "%LOCALAPPDATA%\steward"
```

If the GUI was pinned to the taskbar, unpin it manually before removing the installation.

#### macOS

```bash
launchctl unload -w "$HOME/Library/LaunchAgents/io.github.thefranconiancoder.steward.plist"
rm -f "$HOME/Library/LaunchAgents/io.github.thefranconiancoder.steward.plist"
rm -rf /Applications/Steward.app
# Optional: config and cached update state
rm -rf "$HOME/Library/Application Support/steward"
rm -rf "$HOME/.local/state/steward"
```

Use `~/Applications/Steward.app` instead when Steward was installed there.

### Self updates

The periodic check and the **Check now** action in Settings query GitHub Releases for newer Steward releases; the topbar Settings icon shows an accent dot while one is available. Choosing **Install** downloads the asset matching the running platform, verifies it against the release `SHA256SUMS` file (when present), and uses Wails' updater helper to swap the file or `.app` bundle and relaunch. For macOS the asset must remain a `.zip` with `Steward.app` as its single top-level entry; for Windows the raw `.exe` is updated in place. The unpacked/installed tree must remain writable by the user.

### Publishing a release

Follow `.opencode/skills/wails-release/SKILL.md` from a clean, pushed `main`. Build
the release artifacts for both architectures with the confirmed `VERSION`, then write
`bin/SHA256SUMS`:

```bash
VERSION=X.Y.Z task package:linux
VERSION=X.Y.Z GOARCH=arm64 task package:linux
VERSION=X.Y.Z task build:windows
VERSION=X.Y.Z GOARCH=arm64 task build:windows
VERSION=X.Y.Z task package:macos:zip
task release:checksums
```

Upload the six files from `bin/` to the GitHub release for tag `vX.Y.Z`:

- `steward-linux-amd64` / `steward-linux-arm64`
- `steward-windows-amd64.exe` / `steward-windows-arm64.exe`
- `steward-darwin-universal.zip`
- `SHA256SUMS`

The Wails GitHub provider picks the asset by platform/arch tokens in the filename (`linux`, `windows`, `darwin` + `amd64`/`arm64`/`universal`) and checks its digest against `SHA256SUMS`.

## Files

| Purpose | Default path | Override |
| --- | --- | --- |
| Steward config | `~/.config/steward/config.toml` | `STEWARD_CONFIG_DIR` |
| Update state cache | `~/.local/state/steward/updates.json` | `STEWARD_STATE_DIR` |
| Window state | `~/.local/state/steward/window.json` | `STEWARD_STATE_DIR` |
| Detached Linux log | `~/.local/state/steward/steward.log` | `STEWARD_STATE_DIR` |
| mise local configs | `~/.config/mise/config.toml`, `conf.d/*.toml` | `MISE_CONFIG_DIR` |
| Portier config/apps | `~/.config/portier/config.yaml`, `apps/*.yaml` | `PORTIER_CONFIG_DIR` |
| mise binary override | discovered on PATH and common locations | `STEWARD_MISE_BIN` |

## Architecture

Steward follows Clean Architecture with isolated concrete features, ports declared by consuming features, injected translating adapters, and a single composition root. The full layer rules and dependency directions are documented in `docs/architecture.md` and `docs/adr/0001-clean-architecture-feature-modules.md`.

- `cmd/steward/main.go` handles Wails updater helper mode, flags (`--gui`, `--foreground`, `--version`), IPC wake-up and terminal detach, then delegates to `internal/app`. A no-argument launch first asks the running tray over the per-user IPC endpoint to open/focus the GUI; if no tray answers, it starts the tray and applies the configured startup rule.
- `internal/app` is the composition root and tray lifecycle (not a Clean Architecture layer). It wires features, adapters and infrastructure. The tray supervisor owns the systray icon, single-instance IPC server, periodic checks, desktop/autostart integration, and the single GUI child; it communicates with the GUI over stdio (`focus`/`refresh` commands, JSON event lines `updates`, `updater-restarting`, `updater-restart-failed`).
- `internal/features/{appconfig,environment,mise,miseconfig,portier,updates}` are concrete features with Entities, Use Cases and outgoing ports. They import only their own package and the Go standard library. A feature that needs something from another feature declares only the interface it needs; the origin is irrelevant. There is no central application or `packages` use-case layer.
- `internal/adapters/controller/wails` is the Wails-bound `StewardService`; `presenter/wails` maps use-case outputs to view models; `gateway/*` contains filesystem, mise/Portier CLI, GitHub, system, GUI-event, Wails-updater and feature-bridge gateways. Feature bridges live in `gateway/feature/` and implement ports declared by consuming features, translating between source and target types (for example `mise_for_updates`, `mise_for_portier`, `updates_for_mise`, `portier_for_mise`, `mise_for_environment`, `portier_for_environment`, `updates_for_environment`). They are injected at the composition root.
- `internal/infrastructure/*` is the outer Frameworks & Drivers ring: desktop integration (Wails GUI process, GUI child supervision, macOS reopen handling, terminal detach, Linux desktop entry), embedded web assets, IPC, autostart, URL opening, paths, command runner and atomic file writing.
- `internal/infrastructure/desktop` configures Wails' native `app.Updater` with the GitHub Releases provider and `WindowNone`; `internal/app` binds the Wails updater gateway. The self-update use case drives check/download/install and restart, while the controller refreshes the package snapshot for the UI. The tray closes its IPC endpoint before the helper relaunches so the new tray can bind cleanly. The desktop package also stores only whether the GUI window was maximized in `window.json`, restores that flag via Wails `StartState`, and writes on actual maximize, unmaximize or restore transitions without persisting size or position.
- `task generate:bindings` runs `wails3 generate bindings -ts -i ... ./cmd/steward` into `frontend/bindings`; `frontend/src/lib/api.ts` re-exports the generated `StewardService` plus the shared `errorText` helper, and `frontend/src/lib/models.ts` re-exports the generated presenter view models with UI normalization helpers.
- `frontend/` is a Vite + Svelte 5 app using the released `tool-roll` package. Vite builds into `internal/infrastructure/web/dist`.

## Development checks

`task check` is the full local quality gate: it regenerates bindings, checks Go formatting with `gofumpt`, runs `golangci-lint`, `go vet`, the Go tests with the purego build tags, and `svelte-check --fail-on-warnings` for the frontend.

```bash
task check          # full quality gate
task format:go      # rewrite Go files with gofumpt
task format:check   # fail if any Go file is not gofumpt-clean
task lint:go        # golangci-lint (config in .golangci.yml)
task lint-fix:go    # go mod tidy + go get -u + golangci-lint --fix
task modernize      # go fix with the Wails build tags
task test:go        # go test -tags "production,purego,nofakecgo" ./...
task web:check      # svelte-check in frontend/
```

The Go linter runs with the Wails purego build tags configured in `.golangci.yml`; probing the shared tools manually outside Task requires `CGO_ENABLED=0`.

### Auditing and Git hooks

```bash
task audit          # CycloneDX SBOM (syft), vulnerabilities (grype), licenses (grant)
task hooks          # install lefthook pre-commit and pre-push hooks
```

`task audit` writes a temporary `sbom.json` (ignored, removed afterwards), fails on high or critical vulnerabilities via `.grype.yaml`, and checks dependency licenses against `.grant.yaml` (including OFL-1.1 for Tool Roll's bundled fonts). `lefthook.yml` runs formatting and linting for changed Go files, the frontend check for frontend changes, and the audit when `go.mod`/`go.sum` changes on pre-commit; pre-push runs `task check`.

`frontend/bindings` is generated output; rerun `task generate:bindings` after changing exported methods or model fields of `StewardService` and included types.

## License

MPL-2.0. See [LICENSE](LICENSE).
