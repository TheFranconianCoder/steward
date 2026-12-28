package app

import (
	"log"

	wailscontroller "github.com/TheFranconianCoder/steward/internal/adapters/controller/wails"
	githubgateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/github"
	"github.com/TheFranconianCoder/steward/internal/adapters/gateway/system"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/desktop"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/web"
	wailsapp "github.com/wailsapp/wails/v3/pkg/application"
	wailsupdater "github.com/wailsapp/wails/v3/pkg/updater"
)

// RunGUI composes and starts the Wails GUI child process.
func RunGUI(version string) {
	ensureDesktopEntry()
	deps := buildRuntime(version)
	controller := wailscontroller.New(wailscontroller.Dependencies{
		AppConfig:   deps.appConfig,
		Mise:        deps.mise,
		MiseConfig:  deps.miseConfig,
		Portier:     deps.portier,
		Updates:     deps.updates,
		Environment: deps.environment,
		Browser:     system.Browser{},
		Notifier:    deps.notifier,
	})

	var updaterProvider wailsupdater.Provider
	if deps.releaseErr != nil {
		log.Printf("Steward updater unavailable: %v", deps.releaseErr)
	} else if deps.releaseSource != nil {
		updaterProvider = deps.releaseSource
	}

	platform, arch := githubgateway.Platform()
	desktop.RunGUI(desktop.GUIOptions{
		Version:         version,
		Services:        []wailsapp.Service{wailsapp.NewService(controller)},
		Assets:          web.Dist,
		AppIcon:         web.AppIcon,
		UpdaterProvider: updaterProvider,
		UpdaterPlatform: platform,
		UpdaterArch:     arch,
		BindUpdater:     deps.installer.Set,
	})
}
