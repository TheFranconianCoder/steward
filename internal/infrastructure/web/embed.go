// Package web embeds the built frontend and runtime icons in the binary.
package web

import "embed"

//go:embed all:dist
var Dist embed.FS

//go:embed assets/appicon.png
var AppIcon []byte

//go:embed assets/tray.png
var TrayIconNormal []byte

//go:embed assets/tray-update.png
var TrayIconUpdate []byte
