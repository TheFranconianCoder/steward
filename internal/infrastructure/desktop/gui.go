// Package desktop contains the Windows, macOS and Linux desktop integration,
// including the Wails GUI process, tray-child supervision, autostart helpers,
// and macOS reopen handling.
package desktop

import (
	"bufio"
	"embed"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	wailsupdater "github.com/wailsapp/wails/v3/pkg/updater"
)

// GUIOptions configures one Wails GUI process.
type GUIOptions struct {
	Version         string
	Services        []application.Service
	Assets          embed.FS
	AppIcon         []byte
	UpdaterProvider wailsupdater.Provider
	UpdaterPlatform string
	UpdaterArch     string
	BindUpdater     func(*wailsupdater.Updater)
}

func init() {
	application.RegisterEvent[string]("steward:refresh")
}

// RunGUI starts the Wails GUI process.
func RunGUI(opts GUIOptions) {
	runtime.LockOSThread()

	app := application.New(application.Options{
		Name:        "Steward",
		Description: "Local package manager for mise with Portier awareness",
		Icon:        opts.AppIcon,
		Services:    opts.Services,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(opts.Assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			ApplicationID: ApplicationID,
		},
		LogLevel: 0,
	})

	if opts.UpdaterProvider != nil {
		if err := app.Updater.Init(wailsupdater.Config{
			CurrentVersion: opts.Version,
			Providers:      []wailsupdater.Provider{opts.UpdaterProvider},
			Window:         wailsupdater.WindowNone,
			Platform:       opts.UpdaterPlatform,
			Arch:           opts.UpdaterArch,
		}); err != nil {
			log.Printf("Steward updater unavailable: %v", err)
		} else if opts.BindUpdater != nil {
			opts.BindUpdater(app.Updater)
		}
	}

	savedState := loadWindowState()
	startState := application.WindowStateNormal
	if savedState.Maximized {
		startState = application.WindowStateMaximised
	}
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Steward",
		Width:            1280,
		Height:           860,
		MinWidth:         750,
		MinHeight:        620,
		Frameless:        true,
		StartState:       startState,
		BackgroundColour: application.NewRGB(12, 15, 19),
		URL:              "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
	})
	trackWindowState(window, savedState)

	ready := make(chan struct{})
	var readyOnce sync.Once
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		readyOnce.Do(func() { close(ready) })
	})
	// Only the tray supervisor owns the GUI over stdin. Standalone launches
	// (wails3 dev, manual --gui) have no supervisor pipe, so reading stdin
	// would hit EOF immediately and quit the app before the window appears.
	if os.Getenv("STEWARD_TRAY") == "1" {
		go handleGUICommands(app, os.Stdin, window, ready)
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// handleGUICommands reads newline-delimited commands from the tray process.
func handleGUICommands(app *application.App, input io.Reader, window *application.WebviewWindow, ready <-chan struct{}) {
	ctx := app.Context()
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		command := strings.TrimSpace(scanner.Text())
		switch command {
		case "":
			continue
		case "focus":
			select {
			case <-ready:
				window.Show()
				window.UnMinimise()
				window.Focus()
			case <-ctx.Done():
				return
			}
		case "refresh":
			select {
			case <-ready:
				app.Event.Emit("steward:refresh", time.Now().Format(time.RFC3339))
			case <-ctx.Done():
				return
			}
		default:
			log.Printf("unknown GUI command: %q", command)
		}
	}
	// If stdin closes, the tray process is gone; do not remain as an orphan.
	if ctx.Err() == nil {
		select {
		case <-ready:
			app.Quit()
		case <-ctx.Done():
		}
	}
}
