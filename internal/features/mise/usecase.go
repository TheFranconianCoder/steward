package mise

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// UseCases exposes mise tooling, package snapshot and upgrade workflows.
type UseCases struct {
	deps            Dependencies
	snapshotTimeout time.Duration
	updateTimeout   time.Duration
}

// New creates the mise use cases around injected gateways.
func New(deps Dependencies) *UseCases {
	return &UseCases{
		deps:            deps,
		snapshotTimeout: 30 * time.Second,
		updateTimeout:   3 * time.Minute,
	}
}

// FindBinary returns the resolved mise executable path or an empty string.
func (u *UseCases) FindBinary() string { return u.deps.CLI.FindBinary() }

// Installed reports whether a usable mise binary exists.
func (u *UseCases) Installed() bool { return u.deps.CLI.FindBinary() != "" }

// Version returns the installed mise version string.
func (u *UseCases) Version(ctx context.Context) (string, error) {
	return u.deps.CLI.Version(ctx)
}

// Install runs mise's official installer for the current platform.
func (u *UseCases) Install(ctx context.Context) (CommandResult, error) {
	return u.deps.CLI.Install(ctx)
}

// ListGlobal returns the requested and installed records from the global config.
func (u *UseCases) ListGlobal(ctx context.Context) (map[string][]ToolRecord, error) {
	return u.deps.CLI.ListGlobal(ctx)
}

// ListInstalledAll returns every installed tool record known to mise.
func (u *UseCases) ListInstalledAll(ctx context.Context) (map[string][]ToolRecord, error) {
	return u.deps.CLI.ListInstalledAll(ctx)
}

// OutdatedGlobal returns outdated tools from the global config, sorted by name.
func (u *UseCases) OutdatedGlobal(ctx context.Context) ([]Outdated, error) {
	return u.deps.CLI.OutdatedGlobal(ctx)
}

// Upgrade upgrades one tool or every global tool when tool is empty.
func (u *UseCases) Upgrade(ctx context.Context, tool string) (CommandResult, error) {
	return u.deps.CLI.Upgrade(ctx, tool)
}

// UseGlobal records spec in the global config and installs it.
func (u *UseCases) UseGlobal(ctx context.Context, spec string) (CommandResult, error) {
	return u.deps.CLI.UseGlobal(ctx, spec)
}

// Which resolves a tool's active executable through mise.
func (u *UseCases) Which(ctx context.Context, tool string) (string, error) {
	return u.deps.CLI.Which(ctx, tool)
}

// GetPackages returns installed/requested tools and the cached update state.
func (u *UseCases) GetPackages() (PackageSnapshot, error) {
	state := u.updateState()

	return u.snapshotState(state), nil
}

func (u *UseCases) snapshotState(state UpdateState) PackageSnapshot {
	ctx, cancel := context.WithTimeout(context.Background(), u.snapshotTimeout)
	defer cancel()

	return u.buildSnapshot(ctx, state)
}

func (u *UseCases) updateState() UpdateState {
	if u.deps.Updates == nil {
		return UpdateState{Outdated: []Outdated{}}
	}
	state := u.deps.Updates.LoadState()
	if state.Outdated == nil {
		state.Outdated = []Outdated{}
	}

	return state
}

// CheckUpdates runs a fresh mise tool update check and returns the new snapshot.
func (u *UseCases) CheckUpdates() (PackageSnapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), u.updateTimeout)
	defer cancel()
	var state UpdateState
	if u.deps.Updates != nil {
		state = u.deps.Updates.CheckTools(ctx)
	} else {
		state = UpdateState{Outdated: []Outdated{}}
	}
	if state.Outdated == nil {
		state.Outdated = []Outdated{}
	}
	snapshot := u.snapshotState(state)
	if u.deps.Notifier != nil {
		u.deps.Notifier.UpdatesAvailable(snapshot.UpdateCount)
	}

	return snapshot, nil
}

// UpdateTool upgrades one mise tool.
func (u *UseCases) UpdateTool(tool string) (UpdateResult, error) {
	return u.updateTools(tool)
}

// UpdateAllTools upgrades every global mise tool.
func (u *UseCases) UpdateAllTools() (UpdateResult, error) {
	return u.updateTools("")
}

func (u *UseCases) updateTools(tool string) (UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	result := UpdateResult{Snapshot: PackageSnapshot{Tools: []PackageTool{}, Outdated: []Outdated{}}}
	if !u.Installed() {
		result.Error = "mise is not installed"
		result.Snapshot = u.snapshotState(u.updateState())

		return result, nil
	}
	res, err := u.deps.CLI.Upgrade(ctx, tool)
	result.Output = limitedOutput(res.Stdout, res.Stderr)
	if err != nil {
		result.Error = conciseFailure(res.Stdout, res.Stderr, err)
		result.Snapshot = u.snapshotState(u.updateState())

		return result, nil
	}
	result.Success = true
	result.Warnings = append(result.Warnings, u.reregisterPortierApps(ctx, tool)...)

	checkCtx, checkCancel := context.WithTimeout(context.Background(), u.updateTimeout)
	defer checkCancel()
	var state UpdateState
	if u.deps.Updates != nil {
		state = u.deps.Updates.CheckTools(checkCtx)
	} else {
		state = UpdateState{Outdated: []Outdated{}}
	}
	if state.Outdated == nil {
		state.Outdated = []Outdated{}
	}
	result.Snapshot = u.snapshotState(state)
	if u.deps.Notifier != nil {
		u.deps.Notifier.UpdatesAvailable(0)
	}

	return result, nil
}

// reregisterPortierApps re-registers mise-runner apps with the running Portier
// daemon after the underlying mise tool was updated.
func (u *UseCases) reregisterPortierApps(ctx context.Context, updatedTool string) []string {
	if u.deps.Portier == nil {
		return nil
	}
	status := u.deps.Portier.Status(ctx)
	if !status.Installed || !status.DaemonRunning {
		return nil
	}
	apps, err := u.deps.Portier.ListApps(ctx)
	if err != nil {
		return []string{fmt.Sprintf("Portier re-registration skipped: %v", err)}
	}
	var warnings []string
	for _, app := range apps {
		if app.Runner != "mise" || app.MiseTool == "" {
			continue
		}
		if updatedTool != "" && app.MiseTool != updatedTool && app.Name != updatedTool {
			continue
		}
		regCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		_, regErr := u.deps.Portier.RegisterManifest(regCtx, app.Path)
		cancel()
		if regErr != nil {
			warnings = append(warnings, fmt.Sprintf("Portier re-registration for %s failed: %v", app.Name, regErr))
		}
	}

	return warnings
}

func (u *UseCases) buildSnapshot(ctx context.Context, state UpdateState) PackageSnapshot {
	snapshot := PackageSnapshot{
		MiseInstalled: u.Installed(),
		Tools:         []PackageTool{},
		Outdated:      state.Outdated,
		CheckedAt:     state.LastCheck,
		LastError:     state.LastError,
		Self:          state.Self,
	}
	if snapshot.Outdated == nil {
		snapshot.Outdated = []Outdated{}
	}
	if snapshot.MiseInstalled {
		if version, err := u.Version(ctx); err == nil {
			snapshot.MiseVersion = version
		}
		records, err := u.ListGlobal(ctx)
		if err != nil {
			if snapshot.LastError == "" {
				snapshot.LastError = err.Error()
			}
		} else {
			snapshot.Tools = mergeTools(records, state.Outdated)
		}
	} else if len(state.Outdated) > 0 {
		snapshot.Tools = mergeTools(nil, state.Outdated)
	}

	u.annotatePortierTools(ctx, snapshot.Tools)

	// Count managed mise tool updates only; Steward's own release is exposed
	// through Self and the Settings marker.
	snapshot.UpdateCount = 0
	for _, tool := range snapshot.Tools {
		if tool.HasUpdate {
			snapshot.UpdateCount++
		}
	}

	return snapshot
}

func (u *UseCases) annotatePortierTools(ctx context.Context, tools []PackageTool) {
	if u.deps.Portier == nil {
		return
	}
	apps, err := u.deps.Portier.ListApps(ctx)
	if err != nil {
		return
	}
	managed := map[string][]string{}
	for _, app := range apps {
		if app.Runner == "mise" && app.MiseTool != "" {
			managed[app.MiseTool] = append(managed[app.MiseTool], app.Name)
		}
	}
	for i := range tools {
		names := managed[tools[i].Name]
		if len(names) == 0 {
			continue
		}
		sort.Strings(names)
		tools[i].PortierManaged = true
		tools[i].PortierApps = names
	}
}

func mergeTools(records map[string][]ToolRecord, outdated []Outdated) []PackageTool {
	names := map[string]bool{}
	for name := range records {
		names[name] = true
	}
	outdatedMap := map[string]Outdated{}
	for _, item := range outdated {
		outdatedMap[item.Name] = item
		names[item.Name] = true
	}
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	tools := make([]PackageTool, 0, len(sorted))
	for _, name := range sorted {
		tool := PackageTool{Name: name, InstalledVersions: []string{}}
		seenVersions := map[string]bool{}
		for _, record := range records[name] {
			if tool.Requested == "" {
				if record.RequestedVersion != "" {
					tool.Requested = record.RequestedVersion
				} else {
					tool.Requested = record.Version
				}
			}
			if record.Installed {
				tool.Installed = true
				if !seenVersions[record.Version] {
					seenVersions[record.Version] = true
					tool.InstalledVersions = append(tool.InstalledVersions, record.Version)
				}
				if record.Active {
					tool.Active = true
					tool.Current = record.Version
				}
				if tool.Current == "" {
					tool.Current = record.Version
				}
			}
			if tool.Source == "" && record.Source != nil {
				tool.Source = record.Source.Path
			}
		}
		if item, ok := outdatedMap[name]; ok {
			if tool.Requested == "" {
				tool.Requested = item.Requested
			}
			if tool.Current == "" && item.Current != nil {
				tool.Current = *item.Current
			}
			tool.Latest = item.Latest
			if item.Bump != nil {
				tool.Bump = *item.Bump
			}
			if item.Latest != "" && item.Latest != tool.Current {
				tool.HasUpdate = true
			}
		}
		if !tool.Installed {
			tool.HasUpdate = true
		}
		tools = append(tools, tool)
	}

	return tools
}

func combinedOutput(stdout, stderr string) string {
	var parts []string
	if text := strings.TrimSpace(stdout); text != "" {
		parts = append(parts, text)
	}
	if text := strings.TrimSpace(stderr); text != "" {
		parts = append(parts, text)
	}

	return strings.Join(parts, "\n")
}
