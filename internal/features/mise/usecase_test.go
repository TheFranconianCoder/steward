package mise

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeCLI struct {
	binary            string
	args              []string
	versions          string
	which             string
	upgrade           CommandResult
	upgradeErr        error
	ListGlobalRecords map[string][]ToolRecord
}

func (f *fakeCLI) FindBinary() string { return f.binary }
func (f *fakeCLI) Version(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	return f.versions, nil
}

func (f *fakeCLI) Install(context.Context) (CommandResult, error) {
	return CommandResult{}, nil
}

func (f *fakeCLI) ListGlobal(ctx context.Context) (map[string][]ToolRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return f.ListGlobalRecords, nil
}

func (f *fakeCLI) ListInstalledAll(context.Context) (map[string][]ToolRecord, error) {
	return nil, nil
}
func (f *fakeCLI) OutdatedGlobal(context.Context) ([]Outdated, error) { return nil, nil }
func (f *fakeCLI) Upgrade(_ context.Context, tool string) (CommandResult, error) {
	f.args = append([]string{}, tool)

	return f.upgrade, f.upgradeErr
}

func (f *fakeCLI) UseGlobal(context.Context, string) (CommandResult, error) {
	return CommandResult{}, nil
}

func (f *fakeCLI) Which(context.Context, string) (string, error) {
	return f.which, nil
}

func TestUseCasesDelegateToCLI(t *testing.T) {
	cli := &fakeCLI{binary: "/usr/bin/mise", versions: "2026.1.0", which: "/bin/node"}
	uc := New(Dependencies{CLI: cli})
	if !uc.Installed() || uc.FindBinary() != "/usr/bin/mise" {
		t.Fatal("binary lookup not delegated")
	}
	if version, err := uc.Version(context.Background()); err != nil || version != "2026.1.0" {
		t.Fatalf("version = %q, err=%v", version, err)
	}
	if path, err := uc.Which(context.Background(), "node"); err != nil || path != "/bin/node" {
		t.Fatalf("which = %q, err=%v", path, err)
	}
	if _, err := uc.Upgrade(context.Background(), "node"); err != nil || len(cli.args) != 1 || cli.args[0] != "node" {
		t.Fatalf("upgrade args = %v, err=%v", cli.args, err)
	}
}

func TestMergeToolsShowsAndFlagsUpdates(t *testing.T) {
	current := "24.0.0"
	records := map[string][]ToolRecord{
		"node": {{
			Version:          "24.0.0",
			RequestedVersion: "24",
			Installed:        true,
			Active:           true,
			Source:           &Source{Type: "mise.toml", Path: "/home/me/.config/mise/config.toml"},
		}},
		"jq": {{Version: "latest", RequestedVersion: "latest", Installed: false}},
	}
	outdated := []Outdated{
		{Name: "node", Requested: "24", Current: &current, Latest: "24.1.0"},
		{Name: "ripgrep", Requested: "14", Latest: "14.1.0"},
	}
	tools := mergeTools(records, outdated)
	if len(tools) != 3 {
		t.Fatalf("want 3 tools, got %+v", tools)
	}
	byName := map[string]PackageTool{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	if !byName["node"].HasUpdate || byName["node"].Latest != "24.1.0" {
		t.Fatalf("node update not flagged: %+v", byName["node"])
	}
	if byName["jq"].Installed || !byName["jq"].HasUpdate {
		t.Fatalf("missing jq should be flagged as missing update: %+v", byName["jq"])
	}
	if !byName["ripgrep"].HasUpdate || byName["ripgrep"].Current != "" {
		t.Fatalf("outdated-only tool not merged: %+v", byName["ripgrep"])
	}
}

type stubPortier struct {
	apps []PortierApp
}

func (s stubPortier) Status(context.Context) PortierRuntime {
	return PortierRuntime{}
}
func (s stubPortier) ListApps(context.Context) ([]PortierApp, error) { return s.apps, nil }
func (s stubPortier) RegisterManifest(context.Context, string) (string, error) {
	return "", nil
}

type blockingUpdates struct{}

func (b blockingUpdates) LoadState() UpdateState { return UpdateState{Outdated: []Outdated{}} }
func (b blockingUpdates) CheckTools(ctx context.Context) UpdateState {
	<-ctx.Done()

	return UpdateState{Outdated: []Outdated{}, LastError: ctx.Err().Error()}
}

func TestSnapshotUpdateCountExcludesSelfUpdate(t *testing.T) {
	cli := &fakeCLI{binary: "/usr/bin/mise", versions: "2026.12.15"}
	current := "24.0.0"
	uc := New(Dependencies{CLI: cli})
	snapshot := uc.buildSnapshot(context.Background(), UpdateState{
		Outdated: []Outdated{{Name: "node", Latest: "24.1.0", Current: &current}},
		Self:     SelfStatus{Available: true, Version: "0.3.0"},
	})
	if snapshot.UpdateCount != 1 {
		t.Fatalf("update count = %d, want 1 tool update", snapshot.UpdateCount)
	}
	if !snapshot.Self.Available {
		t.Fatal("self-update state must remain available")
	}
}

func TestCheckUpdatesKeepsToolsAfterCheckTimeout(t *testing.T) {
	cli := &fakeCLI{
		binary:   "/usr/bin/mise",
		versions: "2026.12.15",
		ListGlobalRecords: map[string][]ToolRecord{
			"tachograph": {{Version: "1.12.1", RequestedVersion: "1.12.1", Installed: true, Active: true}},
		},
	}
	uc := New(Dependencies{CLI: cli, Updates: blockingUpdates{}})
	uc.updateTimeout = 20 * time.Millisecond
	uc.snapshotTimeout = time.Second

	snapshot, err := uc.CheckUpdates()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Tools) != 1 || snapshot.Tools[0].Name != "tachograph" {
		t.Fatalf("tool list lost after timeout: %+v", snapshot.Tools)
	}
	if snapshot.LastError == "" {
		t.Fatal("update timeout should remain visible in snapshot")
	}
}

func TestUpdateToolReturnsConciseRateLimitError(t *testing.T) {
	cli := &fakeCLI{
		binary: "/usr/bin/mise",
		upgrade: CommandResult{
			Stdout: strings.Repeat("downloading slowly\n", 200),
			Stderr: "mise ERROR GitHub API rate limit exceeded",
		},
		upgradeErr: errors.New("exit status 1"),
	}
	uc := New(Dependencies{CLI: cli})
	result, err := uc.UpdateTool("node")
	if err != nil {
		t.Fatal(err)
	}
	if result.Success {
		t.Fatal("failed update must not be marked successful")
	}
	if result.Error != "GitHub API rate limit reached. Sign in with `gh auth login` or set GITHUB_TOKEN, then retry." {
		t.Fatalf("error = %q", result.Error)
	}
	if len([]rune(result.Output)) > maxOutputChars {
		t.Fatalf("output was not capped: %d runes", len([]rune(result.Output)))
	}
}

func TestAnnotatePortierTools(t *testing.T) {
	uc := New(Dependencies{Portier: stubPortier{apps: []PortierApp{{
		Name: "roughcast", Runner: "mise", MiseTool: "roughcast",
	}}}})
	tools := []PackageTool{{Name: "node"}, {Name: "roughcast"}}
	uc.annotatePortierTools(context.Background(), tools)
	if tools[0].PortierManaged {
		t.Fatalf("node should not be Portier managed: %+v", tools[0])
	}
	if !tools[1].PortierManaged || len(tools[1].PortierApps) != 1 || tools[1].PortierApps[0] != "roughcast" {
		t.Fatalf("roughcast annotation missing: %+v", tools[1])
	}
}
