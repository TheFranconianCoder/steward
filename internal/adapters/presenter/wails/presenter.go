package wails

import (
	"github.com/TheFranconianCoder/steward/internal/features/appconfig"
	"github.com/TheFranconianCoder/steward/internal/features/environment"
	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/features/miseconfig"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
	"github.com/TheFranconianCoder/steward/internal/features/updates"
)

// PresentAppInfo maps environment output to the view model.
func PresentAppInfo(info environment.AppInfo) AppInfo {
	return AppInfo{
		Version:          info.Version,
		Executable:       info.Executable,
		ReleaseVerified:  info.ReleaseVerified,
		ConfigPath:       info.ConfigPath,
		ConfigExists:     info.ConfigExists,
		MiseInstalled:    info.MiseInstalled,
		MiseVersion:      info.MiseVersion,
		MiseInstallURL:   info.MiseInstallURL,
		PortierInstalled: info.PortierInstalled,
		PortierVersion:   info.PortierVersion,
		PortierBinary:    info.PortierBinary,
		TrayManaged:      info.TrayManaged,
		OS:               info.OS,
		Arch:             info.Arch,
	}
}

// PresentStewardConfig maps Steward config output to the view model.
func PresentStewardConfig(cfg appconfig.Config) StewardConfig {
	return StewardConfig{
		OpenGUIOnStart:  cfg.OpenGUIOnStart,
		CheckForUpdates: cfg.CheckForUpdates,
		AutoStart:       cfg.AutoStart,
		Theme:           cfg.Theme,
	}
}

// PresentMiseFile maps a mise config entity to the view model.
func PresentMiseFile(file miseconfig.File) MiseFile {
	out := MiseFile{
		Path:        file.Path,
		Name:        file.Name,
		Exists:      file.Exists,
		Error:       file.Error,
		Tools:       make([]MiseTool, 0, len(file.Tools)),
		Env:         make([]MiseKeyValue, 0, len(file.Env)),
		Settings:    make([]MiseSetting, 0, len(file.Settings)),
		ToolAliases: make([]MiseKeyValue, 0, len(file.ToolAliases)),
	}
	for _, tool := range file.Tools {
		out.Tools = append(out.Tools, MiseTool{Name: tool.Name, Version: tool.Version, AssetPattern: tool.AssetPattern})
	}
	for _, item := range file.Env {
		out.Env = append(out.Env, MiseKeyValue{Key: item.Key, Value: item.Value, Complex: item.Complex})
	}
	for _, item := range file.Settings {
		out.Settings = append(out.Settings, MiseSetting{Key: item.Key, Value: item.Value, Kind: item.Kind, Complex: item.Complex})
	}
	for _, item := range file.ToolAliases {
		out.ToolAliases = append(out.ToolAliases, MiseKeyValue{Key: item.Key, Value: item.Value, Complex: item.Complex})
	}

	return out
}

// PresentMiseFiles maps mise config entities to view models.
func PresentMiseFiles(files []miseconfig.File) []MiseFile {
	out := make([]MiseFile, 0, len(files))
	for _, file := range files {
		out = append(out, PresentMiseFile(file))
	}

	return out
}

// PresentPackageSnapshot maps a package snapshot to the view model.
func PresentPackageSnapshot(snapshot mise.PackageSnapshot) PackageSnapshot {
	out := PackageSnapshot{
		MiseInstalled: snapshot.MiseInstalled,
		MiseVersion:   snapshot.MiseVersion,
		Tools:         make([]PackageTool, 0, len(snapshot.Tools)),
		Outdated:      make([]OutdatedTool, 0, len(snapshot.Outdated)),
		UpdateCount:   snapshot.UpdateCount,
		CheckedAt:     snapshot.CheckedAt,
		LastError:     snapshot.LastError,
		Self: SelfStatus{
			ReleaseVerified: snapshot.Self.ReleaseVerified,
			Current:         snapshot.Self.Current,
			Available:       snapshot.Self.Available,
			Version:         snapshot.Self.Version,
			ReleaseURL:      snapshot.Self.ReleaseURL,
			Notes:           snapshot.Self.Notes,
			PublishedAt:     snapshot.Self.PublishedAt,
			AssetName:       snapshot.Self.AssetName,
			LastCheck:       snapshot.Self.LastCheck,
			LastError:       snapshot.Self.LastError,
		},
	}
	for _, tool := range snapshot.Tools {
		out.Tools = append(out.Tools, PackageTool{
			Name:              tool.Name,
			Requested:         tool.Requested,
			Current:           tool.Current,
			Latest:            tool.Latest,
			Bump:              tool.Bump,
			Installed:         tool.Installed,
			Active:            tool.Active,
			HasUpdate:         tool.HasUpdate,
			InstalledVersions: append([]string{}, tool.InstalledVersions...),
			Source:            tool.Source,
			PortierManaged:    tool.PortierManaged,
			PortierApps:       append([]string{}, tool.PortierApps...),
		})
	}
	for _, item := range snapshot.Outdated {
		out.Outdated = append(out.Outdated, OutdatedTool{
			Name:      item.Name,
			Requested: item.Requested,
			Current:   item.Current,
			Bump:      item.Bump,
			Latest:    item.Latest,
			Source:    toViewMiseSource(item.Source),
		})
	}

	return out
}

func toViewMiseSource(source *mise.Source) *ToolSource {
	if source == nil {
		return nil
	}

	return &ToolSource{Type: source.Type, Path: source.Path}
}

// PresentUpdateResult maps a package update result to the view model.
func PresentUpdateResult(result mise.UpdateResult) UpdateResult {
	return UpdateResult{
		Success:          result.Success,
		Output:           result.Output,
		Error:            result.Error,
		Warnings:         append([]string{}, result.Warnings...),
		Snapshot:         PresentPackageSnapshot(result.Snapshot),
		RestartScheduled: false,
	}
}

// PresentSelfUpdateResult maps a self-update result plus refreshed snapshot.
func PresentSelfUpdateResult(result updates.SelfUpdateResult, snapshot mise.PackageSnapshot) UpdateResult {
	return UpdateResult{
		Success:          result.Success,
		Output:           result.Output,
		Error:            result.Error,
		Warnings:         append([]string{}, result.Warnings...),
		Snapshot:         PresentPackageSnapshot(snapshot),
		RestartScheduled: result.RestartScheduled,
	}
}

// PresentPortierRegisterResult maps a Portier registration result plus snapshot.
func PresentPortierRegisterResult(result portier.RegisterToolResult, snapshot mise.PackageSnapshot) PortierRegisterResult {
	out := PortierRegisterResult{
		Success:  result.Success,
		Error:    result.Error,
		Output:   result.Output,
		Snapshot: PresentPackageSnapshot(snapshot),
	}
	if result.App != nil {
		app := PresentPortierApp(*result.App)
		out.App = &app
	}

	return out
}

// PresentPortierConfig maps the Portier config entity to the view model.
func PresentPortierConfig(cfg portier.Config) PortierConfig {
	return PortierConfig{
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

// PresentPortierApp maps a Portier manifest entity to the view model.
func PresentPortierApp(app portier.App) PortierApp {
	out := PortierApp{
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
		Env:        make([]PortierKeyValue, 0, len(app.Env)),
	}
	if app.Mise != nil {
		out.Mise = &PortierMiseRunner{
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
		out.Env = append(out.Env, PortierKeyValue{Key: item.Key, Value: item.Value})
	}

	return out
}

// PresentPortierApps maps Portier manifest entities to view models.
func PresentPortierApps(apps []portier.App) []PortierApp {
	out := make([]PortierApp, 0, len(apps))
	for _, app := range apps {
		out = append(out, PresentPortierApp(app))
	}

	return out
}

// PresentPortierStatus maps Portier runtime status to the view model.
func PresentPortierStatus(status portier.Status) PortierStatus {
	out := PortierStatus{
		Installed:     status.Installed,
		Binary:        status.Binary,
		ConfigPath:    status.ConfigPath,
		AppsDir:       status.AppsDir,
		DaemonRunning: status.DaemonRunning,
		Version:       status.Version,
		Apps:          make([]PortierStatusApp, 0, len(status.Apps)),
		Error:         status.Error,
	}
	for _, app := range status.Apps {
		out.Apps = append(out.Apps, PortierStatusApp{
			Name:       app.Name,
			Origin:     app.Origin,
			Mode:       app.Mode,
			State:      app.State,
			Transport:  app.Transport,
			Runner:     app.Runner,
			MiseTool:   app.MiseTool,
			MiseDir:    app.MiseDir,
			PID:        app.PID,
			Restarts:   app.Restarts,
			Active:     app.Active,
			StartedAt:  app.StartedAt,
			LastError:  app.LastError,
			AppVersion: app.AppVersion,
			LogPath:    app.LogPath,
		})
	}

	return out
}
