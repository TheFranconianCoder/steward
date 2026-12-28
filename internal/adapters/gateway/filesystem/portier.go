// Package filesystem contains file-backed gateways for config, manifest and
// update state repositories.
package filesystem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/TheFranconianCoder/steward/internal/features/portier"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/atomicfile"
)

// Aliases keep the YAML codec below readable without sharing implementation
// types across the feature boundary.
type (
	portierApp    = portier.App
	portierConfig = portier.Config
)

type configYAML struct {
	DefaultIP        string `yaml:"default_ip"`
	PortMin          int    `yaml:"port_min"`
	PortMax          int    `yaml:"port_max"`
	LogLevel         string `yaml:"log_level"`
	StartTimeout     string `yaml:"start_timeout"`
	StopTimeout      string `yaml:"stop_timeout"`
	IdleTimeout      string `yaml:"idle_timeout"`
	AllowNonLoopback bool   `yaml:"allow_non_loopback"`
}

type manifestMiseRunner struct {
	Tool         string `yaml:"tool"`
	Dir          string `yaml:"dir,omitempty"`
	Bin          string `yaml:"bin,omitempty"`
	DataDir      string `yaml:"data_dir,omitempty"`
	ConfigDir    string `yaml:"config_dir,omitempty"`
	GlobalConfig string `yaml:"global_config,omitempty"`
	AutoInstall  bool   `yaml:"auto_install,omitempty"`
}

// PortierRepository stores Portier's daemon config and app manifests under
// ConfigDir.
type PortierRepository struct {
	ConfigDir string
}

// NewPortierRepository creates a Portier config repository.
func NewPortierRepository(configDir string) PortierRepository {
	return PortierRepository{ConfigDir: configDir}
}

func (r PortierRepository) Paths() portier.Paths {
	return portier.Paths{
		ConfigPath: configPath(r.ConfigDir),
		AppsDir:    appsDir(r.ConfigDir),
	}
}

func (r PortierRepository) LoadConfig() portier.Config {
	return loadConfig(r.ConfigDir)
}

func (r PortierRepository) SaveConfig(cfg portier.Config) (portier.Config, error) {
	return saveConfig(r.ConfigDir, cfg)
}

func (r PortierRepository) ListApps() ([]portier.App, error) {
	return listApps(r.ConfigDir)
}

func (r PortierRepository) SaveApp(app portier.App) (portier.App, error) {
	return saveApp(r.ConfigDir, app)
}

func (r PortierRepository) DeleteApp(path string) error {
	return deleteApp(r.ConfigDir, path)
}

// MarshalPortierManifest renders one app manifest for the CLI gateway's
// temporary registration file.
func MarshalPortierManifest(app portier.App) ([]byte, error) {
	return yaml.Marshal(manifestFromApp(app))
}

// ConfigPath returns configDir/config.yaml.
func configPath(configDir string) string {
	return filepath.Join(configDir, "config.yaml")
}

// AppsDir returns configDir/apps.
func appsDir(configDir string) string {
	return filepath.Join(configDir, "apps")
}

// LoadConfig reads config.yaml or returns defaults when missing.
func loadConfig(configDir string) portierConfig {
	path := configPath(configDir)
	cfg := portier.DefaultConfig()
	cfg.Path = path
	blob, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg
	}
	if err != nil {
		cfg.Error = err.Error()

		return cfg
	}
	cfg.Exists = true
	raw := configYAML{
		DefaultIP:        cfg.DefaultIP,
		PortMin:          cfg.PortMin,
		PortMax:          cfg.PortMax,
		LogLevel:         cfg.LogLevel,
		StartTimeout:     cfg.StartTimeout,
		StopTimeout:      cfg.StopTimeout,
		IdleTimeout:      cfg.IdleTimeout,
		AllowNonLoopback: cfg.AllowNonLoopback,
	}
	if err := yaml.Unmarshal(blob, &raw); err != nil {
		cfg.Error = fmt.Sprintf("parse %s: %v", path, err)
		cfg.Path = path
		cfg.Exists = true
	} else {
		cfg.DefaultIP = raw.DefaultIP
		cfg.PortMin = raw.PortMin
		cfg.PortMax = raw.PortMax
		cfg.LogLevel = raw.LogLevel
		cfg.StartTimeout = raw.StartTimeout
		cfg.StopTimeout = raw.StopTimeout
		cfg.IdleTimeout = raw.IdleTimeout
		cfg.AllowNonLoopback = raw.AllowNonLoopback
	}
	cfg.Path = path

	return cfg
}

// saveConfig validates and writes config.yaml atomically.
func saveConfig(configDir string, cfg portier.Config) (portier.Config, error) {
	if err := portier.ValidateConfig(cfg); err != nil {
		return portier.Config{}, err
	}
	path := configPath(configDir)
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return portier.Config{}, err
	}
	content, err := yaml.Marshal(configYAML{
		DefaultIP:        cfg.DefaultIP,
		PortMin:          cfg.PortMin,
		PortMax:          cfg.PortMax,
		LogLevel:         cfg.LogLevel,
		StartTimeout:     cfg.StartTimeout,
		StopTimeout:      cfg.StopTimeout,
		IdleTimeout:      cfg.IdleTimeout,
		AllowNonLoopback: cfg.AllowNonLoopback,
	})
	if err != nil {
		return portier.Config{}, err
	}
	header := []byte("# Portier configuration managed by Steward.\n")
	if err := atomicfile.Write(path, append(header, content...), 0o600); err != nil {
		return portier.Config{}, err
	}

	return loadConfig(configDir), nil
}

type manifestYAML struct {
	Contract   int                 `yaml:"contract,omitempty"`
	Name       string              `yaml:"name"`
	Command    string              `yaml:"command,omitempty"`
	Mise       *manifestMiseRunner `yaml:"mise,omitempty"`
	Args       []string            `yaml:"args,omitempty"`
	Cwd        string              `yaml:"cwd,omitempty"`
	Origin     string              `yaml:"origin,omitempty"`
	Mode       string              `yaml:"mode,omitempty"`
	Transport  string              `yaml:"transport,omitempty"`
	Health     string              `yaml:"health,omitempty"`
	Quit       string              `yaml:"quit,omitempty"`
	OpenPath   string              `yaml:"open_path,omitempty"`
	MinPortier string              `yaml:"min_portier,omitempty"`
	Env        map[string]string   `yaml:"env,omitempty"`
}

// listApps reads every app manifest in configDir/apps.
func listApps(configDir string) ([]portierApp, error) {
	dir := appsDir(configDir)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []portierApp{}, nil
	}
	if err != nil {
		return nil, err
	}
	apps := make([]portierApp, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		app, err := loadApp(path)
		if err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })

	return apps, nil
}

func loadApp(path string) (portier.App, error) {
	blob, err := os.ReadFile(path)
	if err != nil {
		return portier.App{}, err
	}
	var raw manifestYAML
	if err := yaml.Unmarshal(blob, &raw); err != nil {
		return portier.App{}, fmt.Errorf("parse %s: %w", path, err)
	}
	app := portier.App{
		Path:       path,
		Name:       raw.Name,
		Contract:   raw.Contract,
		Runner:     "command",
		Command:    raw.Command,
		Mise:       toDomainMiseRunner(raw.Mise),
		Args:       append([]string{}, raw.Args...),
		Cwd:        raw.Cwd,
		Origin:     raw.Origin,
		Mode:       raw.Mode,
		Transport:  raw.Transport,
		Health:     raw.Health,
		Quit:       raw.Quit,
		OpenPath:   raw.OpenPath,
		MinPortier: raw.MinPortier,
		Env:        []portier.KeyValue{},
	}
	if raw.Mise != nil {
		app.Runner = "mise"
		app.Command = ""
	}
	app = portier.NormalizeApp(app)
	keys := make([]string, 0, len(raw.Env))
	for key := range raw.Env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		app.Env = append(app.Env, portier.KeyValue{Key: key, Value: raw.Env[key]})
	}

	return app, nil
}

func toDomainMiseRunner(raw *manifestMiseRunner) *portier.MiseRunner {
	if raw == nil {
		return nil
	}

	return &portier.MiseRunner{
		Tool:         raw.Tool,
		Dir:          raw.Dir,
		Bin:          raw.Bin,
		DataDir:      raw.DataDir,
		ConfigDir:    raw.ConfigDir,
		GlobalConfig: raw.GlobalConfig,
		AutoInstall:  raw.AutoInstall,
	}
}

func toManifestMiseRunner(mise *portier.MiseRunner) *manifestMiseRunner {
	if mise == nil {
		return nil
	}

	return &manifestMiseRunner{
		Tool:         mise.Tool,
		Dir:          mise.Dir,
		Bin:          mise.Bin,
		DataDir:      mise.DataDir,
		ConfigDir:    mise.ConfigDir,
		GlobalConfig: mise.GlobalConfig,
		AutoInstall:  mise.AutoInstall,
	}
}

func manifestFromApp(app portier.App) manifestYAML {
	raw := manifestYAML{
		Contract:   app.Contract,
		Name:       app.Name,
		Command:    strings.TrimSpace(app.Command),
		Args:       append([]string{}, app.Args...),
		Cwd:        strings.TrimSpace(app.Cwd),
		Origin:     strings.TrimSpace(app.Origin),
		Mode:       app.Mode,
		Transport:  app.Transport,
		Health:     app.Health,
		Quit:       app.Quit,
		OpenPath:   app.OpenPath,
		MinPortier: strings.TrimSpace(app.MinPortier),
	}
	if app.Runner == "mise" {
		raw.Command = ""
		raw.Mise = toManifestMiseRunner(app.Mise)
	}
	if len(app.Env) > 0 {
		raw.Env = map[string]string{}
		for _, item := range app.Env {
			raw.Env[item.Key] = item.Value
		}
	}

	return raw
}

// saveApp writes one manifest atomically.
func saveApp(configDir string, app portier.App) (portier.App, error) {
	if err := portier.ValidateApp(app); err != nil {
		return portier.App{}, err
	}
	path, err := appPath(configDir, app)
	if err != nil {
		return portier.App{}, err
	}
	content, err := yaml.Marshal(manifestFromApp(app))
	if err != nil {
		return portier.App{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return portier.App{}, err
	}
	if err := atomicfile.Write(path, content, 0o600); err != nil {
		return portier.App{}, err
	}

	return loadApp(path)
}

// DeleteApp removes a manifest inside configDir/apps.
func deleteApp(configDir, path string) error {
	clean, err := allowedAppPath(configDir, path)
	if err != nil {
		return err
	}
	if err := os.Remove(clean); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func appPath(configDir string, app portier.App) (string, error) {
	if app.Path != "" {
		return allowedAppPath(configDir, app.Path)
	}

	return filepath.Join(appsDir(configDir), app.Name+".yaml"), nil
}

func allowedAppPath(configDir, path string) (string, error) {
	base := filepath.Clean(appsDir(configDir))
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(base, clean)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the Portier apps directory", path)
	}
	if strings.Contains(rel, string(filepath.Separator)) {
		return "", fmt.Errorf("%s must be a direct child of the Portier apps directory", path)
	}
	ext := strings.ToLower(filepath.Ext(rel))
	if ext != ".yaml" && ext != ".yml" {
		return "", fmt.Errorf("%s must be a .yaml or .yml manifest", path)
	}

	return clean, nil
}
