// Package wails contains the view models returned by the Wails controller
// and the presenter functions that map use-case responses onto them.
package wails

import "time"

// AppInfo is the environment summary shown in the sidebar and settings.
type AppInfo struct {
	Version          string `json:"version"`
	Executable       string `json:"executable"`
	ReleaseVerified  bool   `json:"releaseVerified"`
	ConfigPath       string `json:"configPath"`
	ConfigExists     bool   `json:"configExists"`
	MiseInstalled    bool   `json:"miseInstalled"`
	MiseVersion      string `json:"miseVersion,omitempty"`
	MiseInstallURL   string `json:"miseInstallUrl"`
	PortierInstalled bool   `json:"portierInstalled"`
	PortierVersion   string `json:"portierVersion,omitempty"`
	PortierBinary    string `json:"portierBinary,omitempty"`
	TrayManaged      bool   `json:"trayManaged"`
	OS               string `json:"os"`
	Arch             string `json:"arch"`
}

// StewardConfig is the user-editable Steward configuration view model.
type StewardConfig struct {
	OpenGUIOnStart  bool   `json:"openGuiOnStart"`
	CheckForUpdates bool   `json:"checkForUpdates"`
	AutoStart       bool   `json:"autoStart"`
	Theme           string `json:"theme"`
}

// MiseKeyValue is an editable ordered key/value pair in a mise config.
type MiseKeyValue struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Complex bool   `json:"complex,omitempty"`
}

// MiseSetting is one entry of a mise config [settings] table.
type MiseSetting struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Kind    string `json:"kind"`
	Complex bool   `json:"complex,omitempty"`
}

// MiseTool is one entry of a mise config [tools] table.
type MiseTool struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	AssetPattern string `json:"assetPattern"`
}

// MiseFile is the structured view of one local mise TOML file.
type MiseFile struct {
	Path        string         `json:"path"`
	Name        string         `json:"name"`
	Exists      bool           `json:"exists"`
	Error       string         `json:"error,omitempty"`
	Tools       []MiseTool     `json:"tools"`
	Env         []MiseKeyValue `json:"env"`
	Settings    []MiseSetting  `json:"settings"`
	ToolAliases []MiseKeyValue `json:"toolAliases"`
}

// PortierKeyValue is one environment entry in a Portier app manifest.
type PortierKeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// PortierConfig is the editable Portier daemon config.yaml view model.
type PortierConfig struct {
	Path             string `json:"path"`
	Exists           bool   `json:"exists"`
	Error            string `json:"error,omitempty"`
	DefaultIP        string `json:"defaultIp"`
	PortMin          int    `json:"portMin"`
	PortMax          int    `json:"portMax"`
	LogLevel         string `json:"logLevel"`
	StartTimeout     string `json:"startTimeout"`
	StopTimeout      string `json:"stopTimeout"`
	IdleTimeout      string `json:"idleTimeout"`
	AllowNonLoopback bool   `json:"allowNonLoopback"`
}

// PortierMiseRunner is the mise runner block in a Portier manifest.
type PortierMiseRunner struct {
	Tool         string `json:"tool"`
	Dir          string `json:"dir,omitempty"`
	Bin          string `json:"bin,omitempty"`
	DataDir      string `json:"dataDir,omitempty"`
	ConfigDir    string `json:"configDir,omitempty"`
	GlobalConfig string `json:"globalConfig,omitempty"`
	AutoInstall  bool   `json:"autoInstall,omitempty"`
}

// PortierApp is the editable representation of one Portier manifest.
type PortierApp struct {
	Path       string             `json:"path"`
	Name       string             `json:"name"`
	Contract   int                `json:"contract"`
	Runner     string             `json:"runner"`
	Command    string             `json:"command"`
	Mise       *PortierMiseRunner `json:"mise,omitempty"`
	Args       []string           `json:"args"`
	Cwd        string             `json:"cwd"`
	Origin     string             `json:"origin"`
	Mode       string             `json:"mode"`
	Transport  string             `json:"transport"`
	Health     string             `json:"health"`
	Quit       string             `json:"quit"`
	OpenPath   string             `json:"openPath"`
	MinPortier string             `json:"minPortier"`
	Env        []PortierKeyValue  `json:"env"`
}

// PortierStatusApp is one app as reported by the Portier daemon.
type PortierStatusApp struct {
	Name       string `json:"name"`
	Origin     string `json:"origin"`
	Mode       string `json:"mode"`
	State      string `json:"state"`
	Transport  string `json:"transport"`
	Runner     string `json:"runner,omitempty"`
	MiseTool   string `json:"miseTool,omitempty"`
	MiseDir    string `json:"miseDir,omitempty"`
	PID        int    `json:"pid"`
	Restarts   int    `json:"restarts"`
	Active     int    `json:"active"`
	StartedAt  string `json:"startedAt,omitempty"`
	LastError  string `json:"lastError,omitempty"`
	AppVersion string `json:"appVersion,omitempty"`
	LogPath    string `json:"logPath,omitempty"`
}

// PortierStatus is the Portier overview returned to the GUI.
type PortierStatus struct {
	Installed     bool               `json:"installed"`
	Binary        string             `json:"binary,omitempty"`
	ConfigPath    string             `json:"configPath"`
	AppsDir       string             `json:"appsDir"`
	DaemonRunning bool               `json:"daemonRunning"`
	Version       string             `json:"version,omitempty"`
	Apps          []PortierStatusApp `json:"apps"`
	Error         string             `json:"error,omitempty"`
}

// OutdatedTool describes one tool that mise can upgrade.
type OutdatedTool struct {
	Name      string      `json:"name"`
	Requested string      `json:"requested"`
	Current   *string     `json:"current"`
	Bump      *string     `json:"bump"`
	Latest    string      `json:"latest"`
	Source    *ToolSource `json:"source,omitempty"`
}

// ToolSource identifies the config file that requested a tool.
type ToolSource struct {
	Type string `json:"type"`
	Path string `json:"path"`
}

// SelfStatus describes the running Steward binary and its update state.
type SelfStatus struct {
	ReleaseVerified bool      `json:"releaseVerified"`
	Current         string    `json:"current"`
	Available       bool      `json:"available"`
	Version         string    `json:"version,omitempty"`
	ReleaseURL      string    `json:"releaseUrl,omitempty"`
	Notes           string    `json:"notes,omitempty"`
	PublishedAt     string    `json:"publishedAt,omitempty"`
	AssetName       string    `json:"assetName,omitempty"`
	LastCheck       time.Time `json:"lastCheck"`
	LastError       string    `json:"lastError,omitempty"`
}

// PackageTool is one row in the package manager.
type PackageTool struct {
	Name              string   `json:"name"`
	Requested         string   `json:"requested"`
	Current           string   `json:"current"`
	Latest            string   `json:"latest,omitempty"`
	Bump              string   `json:"bump,omitempty"`
	Installed         bool     `json:"installed"`
	Active            bool     `json:"active"`
	HasUpdate         bool     `json:"hasUpdate"`
	InstalledVersions []string `json:"installedVersions"`
	Source            string   `json:"source,omitempty"`
	PortierManaged    bool     `json:"portierManaged"`
	PortierApps       []string `json:"portierApps,omitempty"`
}

// PackageSnapshot is the complete package manager view.
type PackageSnapshot struct {
	MiseInstalled bool           `json:"miseInstalled"`
	MiseVersion   string         `json:"miseVersion,omitempty"`
	Tools         []PackageTool  `json:"tools"`
	Outdated      []OutdatedTool `json:"outdated"`
	UpdateCount   int            `json:"updateCount"`
	CheckedAt     time.Time      `json:"checkedAt"`
	LastError     string         `json:"lastError,omitempty"`
	Self          SelfStatus     `json:"self"`
}

// UpdateResult is returned by package and self update operations.
type UpdateResult struct {
	Success          bool            `json:"success"`
	Output           string          `json:"output"`
	Error            string          `json:"error,omitempty"`
	Warnings         []string        `json:"warnings,omitempty"`
	Snapshot         PackageSnapshot `json:"snapshot"`
	RestartScheduled bool            `json:"restartScheduled"`
}

// PortierRegisterResult is returned by RegisterToolInPortier.
type PortierRegisterResult struct {
	Success  bool            `json:"success"`
	Error    string          `json:"error,omitempty"`
	Output   string          `json:"output,omitempty"`
	App      *PortierApp     `json:"app,omitempty"`
	Snapshot PackageSnapshot `json:"snapshot"`
}
