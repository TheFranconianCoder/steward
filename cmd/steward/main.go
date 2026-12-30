package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/TheFranconianCoder/steward/internal/app"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/desktop"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/ipc"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

// Version is overridden at release build time with -ldflags "-X main.Version=...".
var Version = "0.2.3"

func main() {
	// Wails re-execs this binary with sentinel env vars to swap an update in
	// place and relaunch it. Handle that before any tray/GUI startup.
	updater.HandleHelperMode()

	desktop.SetApplicationUserModelID(desktop.ApplicationID)
	foreground := false
	for _, arg := range os.Args[1:] {
		switch arg {
		case desktop.GUIFlag:
			app.RunGUI(Version)

			return
		case desktop.ForegroundFlag:
			foreground = true
		case "--version":
			fmt.Println("steward " + Version)

			return
		}
	}
	// A running tray owns the GUI. Every no-argument launch acts as an
	// explicit open request while the tray is alive; without a tray, the
	// normal startup rules decide whether the GUI opens.
	if err := ipc.RequestOpen(); err == nil {
		return
	} else if !errors.Is(err, ipc.ErrNotRunning) {
		log.Printf("notify running tray: %v", err)
	}
	if desktop.DetachFromTerminal(foreground) {
		return
	}
	app.RunTray(Version)
}
