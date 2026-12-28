# Process Model and Communication

Steward splits production desktop runs into a tray supervisor process and a Wails GUI child process.
Each process builds the runtime it needs: the tray owns tray/update/IPC duties, while the GUI owns the
window and executes all UI-driven backend use cases in-process. Development runs only the GUI process,
matching the direct `--gui` entry point used by `task dev`.

## Process roles

| Role | Entry point | Owns | Does not own |
| --- | --- | --- | --- |
| Tray supervisor | `steward` without `--gui` (after IPC wake-up), or `steward --foreground` | Tray icon/menu, single-instance IPC endpoint, autostart/desktop entry, config read/write for startup, periodic update check loop, update state marker refresh, GUI child lifetime | Wails window, UI feature execution (mise/Portier/config edits/self-update actions run in the GUI process) |
| Wails GUI child | `steward --gui` launched with `STEWARD_TRAY=1` | Wails window, frontend, in-process runtime and Wails controller (`StewardService`), all UI-driven use cases (mise, Portier, config, environment, updates/self-update), native Wails updater | Tray icon, IPC endpoint, tray update loop, process supervision of itself |
| Standalone GUI / dev | `steward --gui` without `STEWARD_TRAY=1` (used by `task dev`) | Same Wails GUI and in-process runtime/controller as the child | Tray, IPC endpoint, terminal detach, parent/child stdio protocol; stdin is not read |
| Updater helper | Wails sentinel environment handled by `updater.HandleHelperMode()` before any startup work | In-place binary/app-bundle swap and relaunch | Normal tray/GUI startup |

The binary has no HTTP server. The desktop frontend talks to Go through Wails bindings in the same GUI
process; the tray and GUI processes talk only through stdio pipes and the single-instance IPC endpoint.

## Production: tray supervisor and GUI child

```text
steward (tray supervisor)                             steward --gui (Wails child, STEWARD_TRAY=1)
┌────────────────────────────────────────────┐        ┌──────────────────────────────────────────┐
│ systray icon/menu                          │        │ Wails window + frontend                  │
│ IPC server (single-instance open request)  │        │ Wails bindings -> StewardService         │
│ autostart / desktop entry                  │        │ in-process runtime: mise / Portier /     │
│ update loop + shared update-state file     │        │ config / environment / updates / updater │
│ GUIProcess supervisor                      │        │ StdioNotifier (stdout JSON events)        │
└────────────────────────────────────────────┘        └──────────────────────────────────────────┘
        │ stdin: line commands focus / refresh ─────────────────────▶ │
        │ ◀──────────── stdout: JSON event lines ───────────────────── │
        │ stderr: inherited child logs                                 │
        │                                                              │
        └── IPC socket: new launch / tray click sends focus ───────────┘
```

Both processes call `buildRuntime(version)` independently: the tray uses it for config, update checking,
and its own `updates` use cases; the GUI uses it plus the Wails controller. They share persisted files
(config, update state, reopen marker) rather than a backend RPC server.

### Stdio protocol

The supervisor's `desktop.GUIProcess` starts the child with `STEWARD_TRAY=1` and manages two pipes:

- **Tray → child stdin:** plain newline-delimited commands, not JSON.
  - `focus` — show, unminimise, and focus the Wails window.
  - `refresh` — emit the Wails event `steward:refresh` so the UI reloads.
- **Child stdout → tray:** one JSON object per line:
  - `{"event":"updates","count":N}` — update state changed; `count` is omitted when zero because of
    `omitempty`.
  - `{"event":"updater-restarting"}` — the native updater is about to relaunch after a self-update.
  - `{"event":"updater-restart-failed"}` — the updater handoff failed and the old process continues.
- The tray's `readOutput` accepts JSON lines whose `event` field is non-empty; every other stdout line is
  passed to the GUI log sink (`GUI: ...`). Child stderr is inherited by the tray process and goes to its
  log/terminal.
- The child reads stdin only when `STEWARD_TRAY=1`. When stdin closes, the child calls `app.Quit()` so it
  does not remain as an orphan if the tray disappears. The stdin EOF guard waits for the app-ready signal
  before quitting. A standalone `--gui` launch has no stdin reader and does not exit on an unrelated
  closed stdin.
- The tray's `StdioNotifier` writes events to the GUI process's stdout. The tray consumes `updates` to
  refresh its tray icon/menu marker, and consumes `updater-restarting` / `updater-restart-failed` to
  coordinate the IPC endpoint during self-update.
- `focus` and `refresh` are the only tray-to-GUI commands; the GUI never exposes an HTTP API for the tray.

### Self-update and tray coordination

1. The GUI's `InstallSelfUpdate` downloads/stages the release through Wails' updater, writes the reopen
   marker, and — when `Environment.TrayManaged()` is true for a tray child — emits
   `{"event":"updater-restarting"}`.
2. The tray handles that event by closing its IPC endpoint, marking an updater restart as in progress,
   and polling until the GUI child exits, then shutting itself down. This lets Wails' updater helper swap
   the binary and relaunch Steward without the old tray holding the single-instance endpoint.
3. The relaunched tray consumes the reopen marker and opens a fresh GUI. If `Restart` fails, the GUI emits
   `{"event":"updater-restart-failed"}` and the tray reopens its IPC endpoint.
4. The helper path itself runs at the very top of `main.go` (`updater.HandleHelperMode()`) before tray/GUI
   dispatch.

### IPC and trust boundaries

| Mechanism | Purpose | Payloads |
| --- | --- | --- |
| Per-user IPC endpoint (`internal/infrastructure/ipc`) | Single-instance handoff: a second launch wakes the running tray and exits; tray uses it to open/focus the GUI | Newline `open` request; tray calls `GUIProcess.Open()` |
| Wails bindings | Frontend → Go feature controller inside the GUI process | Typed controller methods and JSON view models; no network |
| Stdio stdout JSON events | GUI → tray notifications | `updates`, `updater-restarting`, `updater-restart-failed` |
| Stdio stdin commands | Tray → GUI notifications | `focus`, `refresh` |
| Persisted config/update files | Shared state between independently constructed runtimes | Config file, update state JSON, reopen marker |

No loopback HTTP listener exists for Steward. The tray does not execute mise/Portier operations on behalf
of the GUI; the GUI's own runtime does, and the tray only reacts to the resulting events.

### Lifecycle

1. `main` runs `updater.HandleHelperMode()`. A normal `steward` launch then probes IPC with `RequestOpen`;
   if a tray answers, the new process exits after asking the tray to open/focus the GUI.
2. Without a running tray, Linux terminals detach into a new session unless `--foreground` is passed.
   `RunTray` then claims the IPC endpoint (or exits after notifying an already-running tray), builds the
   tray runtime, loads/writes config, reconciles desktop/autostart state, creates the tray icon/menu,
   starts the update loop, and serves the IPC endpoint.
3. `RunTray` starts the GUI child when this is first run, `openGuiOnStart` is enabled, or the reopen marker
   is present (it waits 200 ms before opening). Clicking the tray, choosing **Open Steward**, a macOS
   reopen event, or an IPC `open` request calls `GUIProcess.Open()`.
4. `GUIProcess.Open()` sends `focus` if the child is alive; otherwise it launches a new `steward --gui`
   child with `STEWARD_TRAY=1`. Closing the window exits only the child. The tray stays alive and the next
   open launches a fresh GUI with a new webview.
5. If the child exits while a normal tray session continues, the tray remains available. On tray Quit,
   `shutdown` cancels the tray context, closes IPC, stops the GUI child, and removes the tray icon.
6. The tray's update loop calls `updates.CheckIfDue`, refreshes its marker, and if the GUI is running sends
   `refresh`. The GUI reports its own update/tool check activity via `{"event":"updates"}` so the tray badge
   stays current.

## Development: direct GUI process

```text
wails3 dev (task dev)
├── blocking build: wails3 task build:dev
├── background:     wails3 task common:dev:frontend  (Vite)
└── primary:        ./bin/steward --gui
                         └── RunGUI
                              ├── buildRuntime + StewardService in-process
                              ├── Wails app/window with embedded or Vite assets
                              └── no tray, IPC, detach or GUI child
```

- `build/config.yml` starts `./bin/steward --gui` as the primary process. Wails dev injects
  `FRONTEND_DEVSERVER_URL` and `WAILS_VITE_PORT`; the standard `common:dev:frontend` background step is
  gated by Wails' TCP readiness check before the primary starts.
- `STEWARD_TRAY` is unset, so `desktop.RunGUI` does not start the stdin command reader. The GUI still builds
  its own runtime and controller and executes all use cases in-process. `main.go` does not run the tray,
  IPC startup, or terminal detach in this mode.
- Vite HMR serves the frontend. Go source edits rebuild and restart the primary GUI process. Closing the
  window ends the dev process, matching the Wails `exit_policy: shutdown` setting.
- Standalone `--gui` and dev have no tray to send `focus`/`refresh`; `StdioNotifier` may still write event
  lines to stdout, where they are harmless terminal output.

## Mode selection

| Invocation | Selection |
| --- | --- |
| `steward` (no arguments) or `steward --foreground` | IPC wake-up, then detached or foreground tray supervisor (`RunTray`) |
| `steward --gui` with `STEWARD_TRAY=1` | GUI child supervised over stdio |
| `steward --gui` without `STEWARD_TRAY=1` | Standalone GUI / `task dev` primary with in-process runtime |
| `steward --version` | Print version and exit |
| Wails updater sentinel environment | `updater.HandleHelperMode()` before all other dispatch |

## Code map

| Concern | Files |
| --- | --- |
| Entry, IPC wake-up, detach, flags, updater helper | `cmd/steward/main.go` |
| Tray supervisor and GUI supervision | `internal/app/tray.go`, `internal/app/wire.go` |
| GUI runtime/controller composition | `internal/app/gui.go` |
| GUI child process, pipes, events, commands | `internal/infrastructure/desktop/process.go`, `internal/infrastructure/desktop/gui.go` |
| Runtime/controller wiring | `internal/app/wire.go`, `internal/adapters/controller/wails/` |
| Stdio event notifier | `internal/adapters/gateway/gui/stdio.go` |
| Tray-managed environment flag | `internal/adapters/gateway/system/environment.go` |
| Self-update events and reopen marker | `internal/features/updates/usecase.go`, `internal/adapters/gateway/wailsupdater/adapter.go`, `internal/infrastructure/paths/` |
| IPC endpoint | `internal/infrastructure/ipc/` |
| Dev config | `build/config.yml`, `Taskfile.yml` |
