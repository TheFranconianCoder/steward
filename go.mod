module github.com/TheFranconianCoder/steward

go 1.27.0

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/Microsoft/go-winio v0.6.2
	github.com/ebitengine/purego v0.11.3
	github.com/gogpu/systray v0.4.3
	github.com/wailsapp/wails/v3 v3.1.0
	golang.org/x/sys v0.51.0
	golang.org/x/term v0.46.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/coder/websocket v1.8.14 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/go-webgpu/goffi v0.6.10 // indirect
	github.com/godbus/dbus/v5 v5.2.4 // indirect
	golang.org/x/mod v0.41.0 // indirect
)

replace github.com/wailsapp/wails/v3 => ../wails/v3
