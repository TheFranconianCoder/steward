// Package portier contains the Portier config, app manifest and runtime state
// entities and use cases.
package portier

import (
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const installSpec = "github:TheFranconianCoder/portier@latest"

var (
	nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	toolRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)
)

// KeyValue is one environment entry in an app manifest.
type KeyValue struct {
	Key   string
	Value string
}

// Config is the editable daemon config.yaml.
type Config struct {
	Path             string
	Exists           bool
	Error            string
	DefaultIP        string
	PortMin          int
	PortMax          int
	LogLevel         string
	StartTimeout     string
	StopTimeout      string
	IdleTimeout      string
	AllowNonLoopback bool
}

// DefaultConfig mirrors Portier's desktop defaults.
func DefaultConfig() Config {
	return Config{
		DefaultIP:    "127.0.0.231",
		PortMin:      40000,
		PortMax:      49999,
		LogLevel:     "info",
		StartTimeout: "30s",
		StopTimeout:  "5s",
		IdleTimeout:  "5m",
	}
}

// ValidateConfig validates daemon settings before writing.
func ValidateConfig(cfg Config) error {
	ip := net.ParseIP(strings.TrimSpace(cfg.DefaultIP))
	if ip == nil {
		return fmt.Errorf("default_ip %q is not an IP address", cfg.DefaultIP)
	}
	if ip.IsUnspecified() {
		return fmt.Errorf("default_ip %q is not a concrete address", cfg.DefaultIP)
	}
	if !ip.IsLoopback() && !cfg.AllowNonLoopback {
		return fmt.Errorf("default_ip %q is not loopback: enable allow_non_loopback to expose every app", cfg.DefaultIP)
	}
	if cfg.PortMin < 1 || cfg.PortMax > 65535 || cfg.PortMin > cfg.PortMax {
		return fmt.Errorf("port range %d-%d is invalid", cfg.PortMin, cfg.PortMax)
	}
	switch strings.ToLower(strings.TrimSpace(cfg.LogLevel)) {
	case "debug", "info", "warn", "warning", "error":
	default:
		return fmt.Errorf("log_level %q must be debug, info, warn or error", cfg.LogLevel)
	}
	start, err := time.ParseDuration(strings.TrimSpace(cfg.StartTimeout))
	if err != nil || start <= 0 {
		return fmt.Errorf("start_timeout %q must be a positive duration", cfg.StartTimeout)
	}
	stop, err := time.ParseDuration(strings.TrimSpace(cfg.StopTimeout))
	if err != nil || stop <= 0 {
		return fmt.Errorf("stop_timeout %q must be a positive duration", cfg.StopTimeout)
	}
	idle, err := time.ParseDuration(strings.TrimSpace(cfg.IdleTimeout))
	if err != nil || idle < 0 {
		return fmt.Errorf("idle_timeout %q must be a duration of zero or more", cfg.IdleTimeout)
	}

	return nil
}

// MiseRunner is the subset of a Portier mise runner stored in a manifest.
type MiseRunner struct {
	Tool         string
	Dir          string
	Bin          string
	DataDir      string
	ConfigDir    string
	GlobalConfig string
	AutoInstall  bool
}

// App is the editable representation of one Portier manifest.
type App struct {
	Path       string
	Name       string
	Contract   int
	Runner     string
	Command    string
	Mise       *MiseRunner
	Args       []string
	Cwd        string
	Origin     string
	Mode       string
	Transport  string
	Health     string
	Quit       string
	OpenPath   string
	MinPortier string
	Env        []KeyValue
}

// NormalizeApp fills the manifest defaults exposed by the editor.
func NormalizeApp(app App) App {
	if app.Mise == nil {
		app.Mise = &MiseRunner{Tool: app.Name}
	}
	if app.Runner == "mise" && app.Mise.Tool == "" {
		app.Mise.Tool = app.Name
	}
	if app.Contract == 0 {
		app.Contract = 1
	}
	if app.Mode == "" {
		app.Mode = "lazy"
	}
	if app.Transport == "" {
		app.Transport = "auto"
	}
	if app.Health == "" {
		app.Health = "/api/v1/status"
	}
	if app.Quit == "" {
		app.Quit = "/api/v1/quit"
	}
	if app.OpenPath == "" {
		app.OpenPath = "/"
	}
	if app.Args == nil {
		app.Args = []string{}
	}
	if app.Env == nil {
		app.Env = []KeyValue{}
	}

	return app
}

// ValidateApp checks the manifest fields exposed by the editor.
func ValidateApp(app App) error {
	if !nameRE.MatchString(app.Name) {
		return fmt.Errorf("name %q must match %s", app.Name, nameRE)
	}
	if app.Runner != "mise" && app.Runner != "command" {
		return fmt.Errorf("runner %q must be command or mise", app.Runner)
	}
	if app.Runner == "mise" {
		if app.Mise == nil {
			return errors.New("mise runner needs a mise block")
		}
		if !toolRE.MatchString(app.Mise.Tool) {
			return fmt.Errorf("mise.tool %q must match %s", app.Mise.Tool, toolRE)
		}
		for name, path := range map[string]string{
			"mise.dir":           app.Mise.Dir,
			"mise.bin":           app.Mise.Bin,
			"mise.data_dir":      app.Mise.DataDir,
			"mise.config_dir":    app.Mise.ConfigDir,
			"mise.global_config": app.Mise.GlobalConfig,
		} {
			if path != "" && !filepath.IsAbs(path) {
				return fmt.Errorf("%s %q must be an absolute path", name, path)
			}
		}
	} else {
		if strings.TrimSpace(app.Command) == "" {
			return errors.New("command must not be empty")
		}
		if !filepath.IsAbs(app.Command) {
			return fmt.Errorf("command %q must be an absolute path", app.Command)
		}
	}
	if app.Cwd != "" && !filepath.IsAbs(app.Cwd) {
		return fmt.Errorf("cwd %q must be an absolute path", app.Cwd)
	}
	switch app.Mode {
	case "lazy", "eager":
	default:
		return fmt.Errorf("mode %q must be lazy or eager", app.Mode)
	}
	switch app.Transport {
	case "auto", "unix", "tcp":
	default:
		return fmt.Errorf("transport %q must be auto, unix or tcp", app.Transport)
	}
	for name, value := range map[string]string{"health": app.Health, "quit": app.Quit, "open_path": app.OpenPath} {
		if value != "" && !strings.HasPrefix(value, "/") {
			return fmt.Errorf("%s %q must start with /", name, value)
		}
	}
	if app.Origin != "" {
		host, portText, err := net.SplitHostPort(app.Origin)
		if err != nil {
			return fmt.Errorf("origin %q: %w", app.Origin, err)
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
			return fmt.Errorf("origin host %q is not a concrete address", host)
		}
		port, err := strconv.Atoi(portText)
		if err != nil || port < 0 || port > 65535 {
			return fmt.Errorf("origin %q has an invalid port", app.Origin)
		}
	}
	for _, item := range app.Env {
		if strings.TrimSpace(item.Key) == "" || strings.ContainsAny(item.Key, "=\x00") {
			return fmt.Errorf("env key %q is invalid", item.Key)
		}
		if strings.ContainsRune(item.Value, '\x00') {
			return fmt.Errorf("env value for %q contains NUL", item.Key)
		}
	}

	return nil
}

// StatusApp is one app as reported by.
type StatusApp struct {
	Name       string
	Origin     string
	Mode       string
	State      string
	Transport  string
	Runner     string
	MiseTool   string
	MiseDir    string
	PID        int
	Restarts   int
	Active     int
	StartedAt  string
	LastError  string
	AppVersion string
	LogPath    string
}

// Status is the overview returned to the GUI.
type Status struct {
	Installed     bool
	Binary        string
	ConfigPath    string
	AppsDir       string
	DaemonRunning bool
	Version       string
	Apps          []StatusApp
	Error         string
}
