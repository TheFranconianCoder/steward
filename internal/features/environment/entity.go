// Package environment owns Steward runtime environment queries and mise
// installation use cases.
package environment

// AppInfo is the environment summary shown in the sidebar and settings.
type AppInfo struct {
	Version          string
	Executable       string
	ReleaseVerified  bool
	ConfigPath       string
	ConfigExists     bool
	MiseInstalled    bool
	MiseVersion      string
	MiseInstallURL   string
	PortierInstalled bool
	PortierVersion   string
	PortierBinary    string
	TrayManaged      bool
	OS               string
	Arch             string
}
