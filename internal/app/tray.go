package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gogpu/systray"

	"github.com/TheFranconianCoder/steward/internal/features/appconfig"
	"github.com/TheFranconianCoder/steward/internal/features/updates"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/autostart"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/desktop"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/ipc"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/web"
)

type trayApp struct {
	tray              *systray.SystemTray
	gui               *desktop.GUIProcess
	updates           *updates.UseCases
	appConfig         *appconfig.UseCases
	ctx               context.Context
	cancel            context.CancelFunc
	openItem          *systray.MenuItem
	statusItem        *systray.MenuItem
	checkItem         *systray.MenuItem
	quitItem          *systray.MenuItem
	ipc               *ipc.Server
	ipcMu             sync.Mutex
	checkMu           sync.Mutex
	shutdownOnce      sync.Once
	updaterRestarting atomic.Bool
}

// RunTray starts the tray supervisor entrypoint.
func RunTray(version string) {
	server, err := ipc.Listen()
	if errors.Is(err, ipc.ErrAlreadyRunning) {
		if reqErr := ipc.RequestOpen(); reqErr != nil {
			log.Printf("steward is already running but could not be notified: %v", reqErr)
		}

		return
	}
	if err != nil {
		log.Printf("tray IPC: %v", err)
		server = nil
	}

	deps := buildRuntime(version)
	cfg, cfgExists, cfgErr := deps.appConfig.Load()
	openFirstRun := !cfgExists || cfgErr != nil
	if !cfgExists {
		if _, err := deps.appConfig.Save(cfg); err != nil {
			log.Printf("write default Steward config: %v", err)
		}
	}
	if cfgErr != nil {
		log.Printf("load Steward config: %v", cfgErr)
	}

	ctx, cancel := context.WithCancel(context.Background())
	launcherPath := paths.LauncherPath()

	ensureDesktopEntry()
	if err := autostart.Apply(cfg.AutoStart, launcherPath); err != nil {
		log.Printf("autostart: %v", err)
	}

	tray, err := systray.New(&systray.Options{ID: "steward"})
	if err != nil {
		log.Fatalf("create tray: %v", err)
	}

	t := &trayApp{
		tray:      tray,
		updates:   deps.updates,
		appConfig: deps.appConfig,
		ipc:       server,
		ctx:       ctx,
		cancel:    cancel,
	}
	defer t.closeIPC()
	t.gui = desktop.NewGUIProcess(launcherPath, t.handleGUIEvent, func(line string) { log.Printf("GUI: %s", line) })
	desktop.InstallReopenHandler(t.gui.Open)

	menu := systray.NewMenu()
	t.openItem = menu.Add("Open Steward", t.gui.Open)
	t.statusItem = menu.Add("Not checked yet", nil)
	t.statusItem.SetDisabled(true)
	t.checkItem = menu.Add("Check for updates", t.checkNow)
	menu.AddSeparator()
	t.quitItem = menu.Add("Quit Steward", t.shutdown)

	tray.SetIcon(web.TrayIconNormal)
	tray.SetTooltip("Steward")
	tray.SetMenu(menu)
	tray.OnClick(t.gui.Open)
	tray.Show()

	// Apply the persisted result immediately before any new check runs.
	t.refreshMarker()

	if server != nil {
		go server.Serve(t.gui.Open)
	}
	go t.updateLoop()

	reopen := os.Getenv("STEWARD_REOPEN_GUI") == "1" || paths.ConsumeReopenMarker()
	if openFirstRun || cfg.OpenGUIOnStart || reopen {
		go func() {
			time.Sleep(200 * time.Millisecond)
			t.gui.Open()
		}()
	}

	if err := tray.Run(); err != nil {
		log.Printf("tray stopped: %v", err)
	}
	t.gui.Stop()
	t.closeIPC()
	cancel()
}

func (t *trayApp) shutdown() {
	t.shutdownOnce.Do(func() {
		t.cancel()
		t.closeIPC()
		t.gui.Stop()
		t.tray.Remove()
	})
}

func (t *trayApp) closeIPC() {
	t.ipcMu.Lock()
	server := t.ipc
	t.ipc = nil
	t.ipcMu.Unlock()
	if server != nil {
		//nolint:errcheck // closing the control endpoint has no recovery path
		_ = server.Close()
	}
}

func (t *trayApp) openIPC() {
	server, err := ipc.Listen()
	if err != nil {
		log.Printf("tray IPC: %v", err)

		return
	}
	t.ipcMu.Lock()
	if t.ipc != nil {
		t.ipcMu.Unlock()
		//nolint:errcheck // closing a duplicate control endpoint has no recovery path
		_ = server.Close()

		return
	}
	t.ipc = server
	t.ipcMu.Unlock()
	go server.Serve(t.gui.Open)
}

func (t *trayApp) checkNow() {
	go func() {
		t.runCheck(true)
	}()
}

func (t *trayApp) runCheck(force bool) {
	t.checkMu.Lock()
	defer t.checkMu.Unlock()
	if t.checkItem != nil {
		t.checkItem.SetLabel("Checking for updates…")
		t.checkItem.SetDisabled(true)
		defer func() {
			t.checkItem.SetLabel("Check for updates")
			t.checkItem.SetDisabled(false)
		}()
	}
	_, _ = t.updates.CheckIfDue(t.ctx, force)
	t.refreshMarker()
	if t.gui.Running() {
		if err := t.gui.Send("refresh"); err != nil {
			log.Printf("refresh GUI: %v", err)
		}
	}
}

func (t *trayApp) refreshMarker() {
	state := t.updates.LoadState()
	count := state.UpdateCount()
	if count > 0 {
		t.tray.SetIcon(web.TrayIconUpdate)
		noun := "updates"
		if count == 1 {
			noun = "update"
		}
		t.tray.SetTooltip(fmt.Sprintf("Steward — %d %s available", count, noun))
		t.statusItem.SetLabel(fmt.Sprintf("%d %s available", count, noun))
		t.statusItem.SetDisabled(false)
		t.statusItem.SetOnClick(t.gui.Open)

		return
	}
	t.tray.SetIcon(web.TrayIconNormal)
	switch {
	case state.LastCheck.IsZero():
		t.tray.SetTooltip("Steward — not checked yet")
		t.statusItem.SetLabel("Not checked yet")
	case state.LastError != "":
		t.tray.SetTooltip("Steward — update check failed")
		t.statusItem.SetLabel("Update check failed")
	default:
		t.tray.SetTooltip("Steward — up to date")
		t.statusItem.SetLabel("Up to date")
	}
	t.statusItem.SetDisabled(true)
	t.statusItem.SetOnClick(nil)
}

func (t *trayApp) updateLoop() {
	for {
		cfg, exists, err := t.appConfig.Load()
		if err != nil {
			log.Printf("load Steward config: %v", err)
		}
		if !exists {
			cfg = appconfig.Default()
		}
		if !cfg.CheckForUpdates {
			select {
			case <-t.ctx.Done():
				return
			case <-time.After(time.Hour):
				continue
			}
		}
		state := t.updates.LoadState()
		now := time.Now()
		if updates.Due(state.LastCheck, now) || updates.Due(state.Self.LastCheck, now) {
			t.runCheck(false)
			state = t.updates.LoadState()
		}
		next := updates.NextDue(state.LastCheck, time.Now())
		if selfNext := updates.NextDue(state.Self.LastCheck, time.Now()); selfNext.Before(next) {
			next = selfNext
		}
		wait := max(time.Until(next), time.Second)
		timer := time.NewTimer(wait)
		select {
		case <-t.ctx.Done():
			timer.Stop()

			return
		case <-timer.C:
		}
	}
}

func (t *trayApp) handleGUIEvent(event desktop.GUIEvent) {
	switch event.Event {
	case "updates":
		t.refreshMarker()
	case "updater-restarting":
		// Release the control endpoint before Wails' helper relaunches the
		// updated binary, so the new tray binds instead of waking this one.
		t.closeIPC()
		t.updaterRestarting.Store(true)
		go t.awaitUpdaterQuit()
	case "updater-restart-failed":
		t.updaterRestarting.Store(false)
		t.openIPC()
	default:
		log.Printf("GUI event: %+v", event)
	}
}

// awaitUpdaterQuit releases the tray and IPC endpoint once the GUI process
// exits for a native updater restart, so the relaunched binary starts a fresh
// tray instead of waking this old process.
func (t *trayApp) awaitUpdaterQuit() {
	for t.updaterRestarting.Load() {
		if !t.gui.Running() {
			t.shutdown()

			return
		}
		time.Sleep(25 * time.Millisecond)
	}
}
