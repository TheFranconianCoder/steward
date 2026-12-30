// Package wails is the driving RPC controller bound to the Wails GUI. It
// translates view-model requests into use-case inputs and presents responses.
package wails

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	presenter "github.com/TheFranconianCoder/steward/internal/adapters/presenter/wails"
	"github.com/TheFranconianCoder/steward/internal/features/appconfig"
	"github.com/TheFranconianCoder/steward/internal/features/environment"
	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/features/miseconfig"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
	"github.com/TheFranconianCoder/steward/internal/features/updates"
)

// Browser opens an external URL for UI actions.
type Browser interface {
	OpenURL(rawURL string) error
}

// Notifier reports UI-driven refresh events to the tray supervisor.
type Notifier interface {
	UpdatesAvailable(count int)
}

// Dependencies are the concrete feature use cases and adapters injected into
// the Wails controller.
type Dependencies struct {
	AppConfig   *appconfig.UseCases
	Mise        *mise.UseCases
	MiseConfig  *miseconfig.UseCases
	Portier     *portier.UseCases
	Updates     *updates.UseCases
	Environment *environment.UseCases
	Browser     Browser
	Notifier    Notifier
}

// StewardService is the Wails-bound service for the GUI process.
type StewardService struct {
	appConfig    *appconfig.UseCases
	mise         *mise.UseCases
	miseConfig   *miseconfig.UseCases
	portier      *portier.UseCases
	updates      *updates.UseCases
	environment  *environment.UseCases
	browser      Browser
	notifier     Notifier
	configMu     sync.Mutex
	opsMu        sync.Mutex
	portierOpsMu sync.Mutex
}

// New creates the Wails controller around feature use cases and gateway ports.
func New(deps Dependencies) *StewardService {
	return &StewardService{
		appConfig:   deps.AppConfig,
		mise:        deps.Mise,
		miseConfig:  deps.MiseConfig,
		portier:     deps.Portier,
		updates:     deps.Updates,
		environment: deps.Environment,
		browser:     deps.Browser,
		notifier:    deps.Notifier,
	}
}

// GetAppInfo returns the current environment and install method.
func (s *StewardService) GetAppInfo() (presenter.AppInfo, error) {
	info, err := s.environment.GetAppInfo()

	return presenter.PresentAppInfo(info), err
}

// InstallMise runs the official mise installer and returns the refreshed info.
func (s *StewardService) InstallMise() (presenter.AppInfo, error) {
	s.opsMu.Lock()
	defer s.opsMu.Unlock()
	info, err := s.environment.InstallMise()

	return presenter.PresentAppInfo(info), err
}

// GetStewardConfig returns Steward's own config.toml, creating defaults on
// first use when the file does not exist yet.
func (s *StewardService) GetStewardConfig() (presenter.StewardConfig, error) {
	cfg, err := s.appConfig.Get()

	return presenter.PresentStewardConfig(cfg), err
}

// SaveStewardConfig validates and writes Steward's own config.toml.
func (s *StewardService) SaveStewardConfig(cfg presenter.StewardConfig) (presenter.StewardConfig, error) {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	saved, err := s.appConfig.Save(appconfig.Config{
		OpenGUIOnStart:  cfg.OpenGUIOnStart,
		CheckForUpdates: cfg.CheckForUpdates,
		AutoStart:       cfg.AutoStart,
		Theme:           cfg.Theme,
	})

	return presenter.PresentStewardConfig(saved), err
}

// OpenURL opens an external http(s) URL in the default browser.
func (s *StewardService) OpenURL(rawURL string) error {
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return fmt.Errorf("unsupported URL %q", rawURL)
	}

	return s.browser.OpenURL(rawURL)
}

// ListMiseConfigs lists local user mise config files.
func (s *StewardService) ListMiseConfigs() ([]presenter.MiseFile, error) {
	files, err := s.miseConfig.ListFiles()

	return presenter.PresentMiseFiles(files), err
}

// SaveMiseConfig writes one local user mise config file.
func (s *StewardService) SaveMiseConfig(file presenter.MiseFile) (presenter.MiseFile, error) {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	saved, err := s.miseConfig.SaveFile(fromViewMiseFile(file))
	if err != nil {
		return presenter.MiseFile{}, err
	}

	return presenter.PresentMiseFile(saved), nil
}

// GetPackages returns installed/requested tools and the cached update state.
func (s *StewardService) GetPackages() (presenter.PackageSnapshot, error) {
	snapshot, err := s.mise.GetPackages()

	return presenter.PresentPackageSnapshot(snapshot), err
}

// CheckUpdates runs a fresh mise tool update check and returns the new snapshot.
func (s *StewardService) CheckUpdates() (presenter.PackageSnapshot, error) {
	s.opsMu.Lock()
	defer s.opsMu.Unlock()
	snapshot, err := s.mise.CheckUpdates()

	return presenter.PresentPackageSnapshot(snapshot), err
}

// CheckSelfUpdate runs a fresh Steward release check and returns the refreshed
// package snapshot. It is independent of the mise tool update check.
func (s *StewardService) CheckSelfUpdate() (presenter.PackageSnapshot, error) {
	s.opsMu.Lock()
	defer s.opsMu.Unlock()
	state := s.updates.CheckSelf(context.Background())
	snapshot, err := s.mise.GetPackages()
	if s.notifier != nil {
		s.notifier.UpdatesAvailable(state.UpdateCount())
	}

	return presenter.PresentPackageSnapshot(snapshot), err
}

// UpdateTool upgrades one mise tool.
func (s *StewardService) UpdateTool(tool string) (presenter.UpdateResult, error) {
	s.opsMu.Lock()
	defer s.opsMu.Unlock()
	result, err := s.mise.UpdateTool(tool)

	return presenter.PresentUpdateResult(result), err
}

// UpdateAllTools upgrades every global mise tool.
func (s *StewardService) UpdateAllTools() (presenter.UpdateResult, error) {
	s.opsMu.Lock()
	defer s.opsMu.Unlock()
	result, err := s.mise.UpdateAllTools()

	return presenter.PresentUpdateResult(result), err
}

// CheckNativePortierTool reports whether the tool ships a native Portier
// install command that Steward should use instead of a generic manifest.
func (s *StewardService) CheckNativePortierTool(tool string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.portier.CheckNativeTool(ctx, strings.TrimSpace(tool))
}

// RegisterToolInPortier creates a mise-runner Portier app for a tool and
// registers it with the running daemon.
func (s *StewardService) RegisterToolInPortier(toolName, appName string, args []string, mode string) (presenter.PortierRegisterResult, error) {
	s.portierOpsMu.Lock()
	defer s.portierOpsMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	result, err := s.portier.RegisterTool(ctx, toolName, appName, args, mode)
	snapshot, snapshotErr := s.mise.GetPackages()
	if err == nil {
		err = snapshotErr
	}
	if s.notifier != nil {
		s.notifier.UpdatesAvailable(0)
	}

	return presenter.PresentPortierRegisterResult(result, snapshot), err
}

// InstallSelfUpdate downloads and stages the latest Steward release, then
// hands off to Wails' updater helper to swap the binary or .app bundle and
// relaunch Steward.
func (s *StewardService) InstallSelfUpdate() (presenter.UpdateResult, error) {
	s.opsMu.Lock()
	defer s.opsMu.Unlock()
	result, err := s.updates.InstallSelfUpdate()
	snapshot, snapshotErr := s.mise.GetPackages()
	if err == nil {
		err = snapshotErr
	}

	return presenter.PresentSelfUpdateResult(result, snapshot), err
}

// GetPortierStatus returns installation and live daemon state.
func (s *StewardService) GetPortierStatus() (presenter.PortierStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	return presenter.PresentPortierStatus(s.portier.GetStatus(ctx)), nil
}

// InstallPortier installs Portier through mise's github backend.
func (s *StewardService) InstallPortier() (presenter.PortierStatus, error) {
	s.portierOpsMu.Lock()
	defer s.portierOpsMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	err := s.portier.Install(ctx)

	return presenter.PresentPortierStatus(s.portier.GetStatus(ctx)), err
}

// GetPortierConfig returns the editable Portier daemon config.
func (s *StewardService) GetPortierConfig() (presenter.PortierConfig, error) {
	return presenter.PresentPortierConfig(s.portier.GetConfig()), nil
}

// SavePortierConfig validates and writes Portier's config.yaml.
func (s *StewardService) SavePortierConfig(cfg presenter.PortierConfig) (presenter.PortierConfig, error) {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	saved, err := s.portier.SaveConfig(fromViewPortierConfig(cfg))
	if err != nil {
		return presenter.PortierConfig{}, err
	}

	return presenter.PresentPortierConfig(saved), nil
}

// ListPortierApps lists editable Portier app manifests.
func (s *StewardService) ListPortierApps() ([]presenter.PortierApp, error) {
	apps, err := s.portier.ListApps()

	return presenter.PresentPortierApps(apps), err
}

// SavePortierApp writes one Portier app manifest.
func (s *StewardService) SavePortierApp(app presenter.PortierApp) (presenter.PortierApp, error) {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	saved, err := s.portier.SaveApp(fromViewPortierApp(app))
	if err != nil {
		return presenter.PortierApp{}, err
	}

	return presenter.PresentPortierApp(saved), nil
}

// DeletePortierApp removes one Portier app manifest.
func (s *StewardService) DeletePortierApp(path string) error {
	s.configMu.Lock()
	defer s.configMu.Unlock()

	return s.portier.DeleteApp(path)
}

// ControlPortierApp starts, stops or restarts a Portier app.
func (s *StewardService) ControlPortierApp(action, name string) (presenter.PortierStatus, error) {
	s.portierOpsMu.Lock()
	defer s.portierOpsMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	output, err := s.portier.Control(ctx, action, name)
	status := s.portier.GetStatus(ctx)
	if err != nil {
		if output != "" {
			return presenter.PresentPortierStatus(status), fmt.Errorf("%w: %s", err, strings.TrimSpace(output))
		}

		return presenter.PresentPortierStatus(status), err
	}

	return presenter.PresentPortierStatus(status), nil
}

// OpenPortierApp starts an app if needed and opens its stable loopback URL.
func (s *StewardService) OpenPortierApp(name string) (string, error) {
	s.portierOpsMu.Lock()
	defer s.portierOpsMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	return s.portier.OpenApp(ctx, name)
}

// RestartPortierDaemon asks the running Portier daemon to restart.
func (s *StewardService) RestartPortierDaemon() (presenter.PortierStatus, error) {
	s.portierOpsMu.Lock()
	defer s.portierOpsMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := s.portier.RestartDaemon(ctx)

	return presenter.PresentPortierStatus(s.portier.GetStatus(ctx)), err
}

func fromViewMiseFile(file presenter.MiseFile) miseconfig.File {
	out := miseconfig.File{
		Path:        file.Path,
		Name:        file.Name,
		Exists:      file.Exists,
		Error:       file.Error,
		Tools:       make([]miseconfig.Tool, 0, len(file.Tools)),
		Env:         make([]miseconfig.KeyValue, 0, len(file.Env)),
		Settings:    make([]miseconfig.Setting, 0, len(file.Settings)),
		ToolAliases: make([]miseconfig.KeyValue, 0, len(file.ToolAliases)),
	}
	for _, tool := range file.Tools {
		out.Tools = append(out.Tools, miseconfig.Tool{Name: tool.Name, Version: tool.Version, AssetPattern: tool.AssetPattern})
	}
	for _, item := range file.Env {
		out.Env = append(out.Env, miseconfig.KeyValue{Key: item.Key, Value: item.Value, Complex: item.Complex})
	}
	for _, item := range file.Settings {
		out.Settings = append(out.Settings, miseconfig.Setting{Key: item.Key, Value: item.Value, Kind: item.Kind, Complex: item.Complex})
	}
	for _, item := range file.ToolAliases {
		out.ToolAliases = append(out.ToolAliases, miseconfig.KeyValue{Key: item.Key, Value: item.Value, Complex: item.Complex})
	}

	return out
}

func fromViewPortierConfig(cfg presenter.PortierConfig) portier.Config {
	return portier.Config{
		Path:             cfg.Path,
		Exists:           cfg.Exists,
		Error:            cfg.Error,
		DefaultIP:        cfg.DefaultIP,
		PortMin:          cfg.PortMin,
		PortMax:          cfg.PortMax,
		LogLevel:         cfg.LogLevel,
		StartTimeout:     cfg.StartTimeout,
		StopTimeout:      cfg.StopTimeout,
		IdleTimeout:      cfg.IdleTimeout,
		AllowNonLoopback: cfg.AllowNonLoopback,
	}
}

func fromViewPortierApp(app presenter.PortierApp) portier.App {
	out := portier.App{
		Path:       app.Path,
		Name:       app.Name,
		Contract:   app.Contract,
		Runner:     app.Runner,
		Command:    app.Command,
		Args:       append([]string{}, app.Args...),
		Cwd:        app.Cwd,
		Origin:     app.Origin,
		Mode:       app.Mode,
		Transport:  app.Transport,
		Health:     app.Health,
		Quit:       app.Quit,
		OpenPath:   app.OpenPath,
		MinPortier: app.MinPortier,
		Env:        make([]portier.KeyValue, 0, len(app.Env)),
	}
	if app.Mise != nil {
		out.Mise = &portier.MiseRunner{
			Tool:         app.Mise.Tool,
			Dir:          app.Mise.Dir,
			Bin:          app.Mise.Bin,
			DataDir:      app.Mise.DataDir,
			ConfigDir:    app.Mise.ConfigDir,
			GlobalConfig: app.Mise.GlobalConfig,
			AutoInstall:  app.Mise.AutoInstall,
		}
	}
	for _, item := range app.Env {
		out.Env = append(out.Env, portier.KeyValue{Key: item.Key, Value: item.Value})
	}

	return out
}
