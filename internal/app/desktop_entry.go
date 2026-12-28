package app

import (
	"log"

	"github.com/TheFranconianCoder/steward/internal/infrastructure/desktop"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/web"
)

func ensureDesktopEntry() {
	if err := desktop.EnsureDesktopEntry(desktop.ApplicationID, web.AppIcon, paths.LauncherPath()); err != nil {
		log.Printf("desktop integration: %v", err)
	}
}
