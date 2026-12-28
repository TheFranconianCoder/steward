// Package portiercli translates the portier feature's outgoing CLI boundary
// into Portier process invocations.
package portiercli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/TheFranconianCoder/steward/internal/adapters/gateway/filesystem"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
)

// Gateway talks to the Portier CLI and resolves its binary.
type Gateway struct {
	Runner   runner.Runner
	Tools    portier.ToolResolver
	HomeDir  string
	LookPath func(string) (string, error)
}

// New creates a Portier CLI gateway.
func New(r runner.Runner, tools portier.ToolResolver) *Gateway {
	return &Gateway{
		Runner:   r,
		Tools:    tools,
		LookPath: exec.LookPath,
	}
}

// FindBinary resolves portier from PATH, mise or common install locations.
func (g *Gateway) FindBinary(ctx context.Context) string {
	if g.LookPath != nil {
		if found, err := g.LookPath("portier"); err == nil && found != "" {
			return found
		}
	}
	if g.Tools != nil && g.Tools.Installed() {
		if found, err := g.Tools.Which(ctx, "portier"); err == nil && found != "" {
			if info, statErr := os.Stat(found); statErr == nil && !info.IsDir() {
				return found
			}
		}
	}
	home := g.homeDir()
	for _, candidate := range []string{
		filepath.Join(home, ".local", "bin", "portier"),
		filepath.Join(home, ".local", "share", "mise", "shims", "portier"),
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return candidate
		}
	}

	return ""
}

// Version returns the installed Portier CLI version.
func (g *Gateway) Version(ctx context.Context) (string, error) {
	binary := g.FindBinary(ctx)
	if binary == "" {
		return "", errors.New("portier is not installed")
	}
	res, err := g.Runner.Run(ctx, g.homeDir(), nil, binary, "version")
	if err != nil {
		return "", fmt.Errorf("portier version: %s", commandError(res, err))
	}
	fields := strings.Fields(res.Stdout)
	if len(fields) == 0 {
		return "", errors.New("portier version returned no version")
	}

	return fields[0], nil
}

type rawStatusApp struct {
	Name       string `json:"name"`
	Origin     string `json:"origin"`
	Mode       string `json:"mode"`
	State      string `json:"state"`
	Transport  string `json:"transport"`
	Runner     string `json:"runner"`
	MiseTool   string `json:"mise_tool"`
	MiseDir    string `json:"mise_dir"`
	PID        int    `json:"pid"`
	Restarts   int    `json:"restarts"`
	Active     int    `json:"active"`
	StartedAt  string `json:"started_at"`
	LastError  string `json:"last_error"`
	AppVersion string `json:"app_version"`
	LogPath    string `json:"log_path"`
}

// Status reads `portier status --json`.
func (g *Gateway) Status(ctx context.Context) (portier.RuntimeStatus, error) {
	binary := g.FindBinary(ctx)
	if binary == "" {
		return portier.RuntimeStatus{}, errors.New("portier is not installed")
	}
	res, err := g.Runner.Run(ctx, g.homeDir(), nil, binary, "status", "--json")
	if err != nil {
		return portier.RuntimeStatus{}, errors.New(commandError(res, err))
	}
	var raw struct {
		Version string         `json:"version"`
		Apps    []rawStatusApp `json:"apps"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &raw); err != nil {
		return portier.RuntimeStatus{}, fmt.Errorf("decode portier status: %w", err)
	}
	status := portier.RuntimeStatus{Version: raw.Version, Apps: make([]portier.StatusApp, 0, len(raw.Apps))}
	for _, app := range raw.Apps {
		status.Apps = append(status.Apps, portier.StatusApp{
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

	return status, nil
}

// RegisterManifest registers an existing manifest file with the running daemon.
func (g *Gateway) RegisterManifest(ctx context.Context, manifestPath string) (string, error) {
	binary := g.FindBinary(ctx)
	if binary == "" {
		return "", errors.New("portier is not installed")
	}
	res, err := g.Runner.Run(ctx, g.homeDir(), nil, binary, "register", "--manifest", manifestPath, "--open=false")
	output := strings.TrimSpace(strings.TrimSpace(res.Stdout) + "\n" + strings.TrimSpace(res.Stderr))
	if err != nil {
		return output, errors.New(commandError(res, err))
	}

	return output, nil
}

// RegisterApp writes a temporary manifest and lets Portier register it.
func (g *Gateway) RegisterApp(ctx context.Context, app portier.App) (string, error) {
	content, err := filesystem.MarshalPortierManifest(app)
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp("", "steward-portier-*.yaml")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	//nolint:errcheck // best-effort cleanup of a temp file
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		//nolint:errcheck // already handling a write or chmod failure
		_ = tmp.Close()

		return "", err
	}
	if _, err := tmp.Write(content); err != nil {
		//nolint:errcheck // already handling a write or chmod failure
		_ = tmp.Close()

		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}

	return g.RegisterManifest(ctx, tmpName)
}

// Control runs start, stop or restart-app for an app.
func (g *Gateway) Control(ctx context.Context, action, name string) (string, error) {
	binary := g.FindBinary(ctx)
	if binary == "" {
		return "", errors.New("portier is not installed")
	}
	res, err := g.Runner.Run(ctx, g.homeDir(), nil, binary, action, name)
	if err != nil {
		return res.Stdout + res.Stderr, errors.New(commandError(res, err))
	}

	return strings.TrimSpace(res.Stdout), nil
}

// Restart asks the running daemon to restart.
func (g *Gateway) Restart(ctx context.Context) (portier.CommandResult, error) {
	binary := g.FindBinary(ctx)
	if binary == "" {
		return portier.CommandResult{}, errors.New("portier is not installed")
	}
	res, err := g.Runner.Run(ctx, g.homeDir(), nil, binary, "restart")

	return portier.CommandResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, err
}

func (g *Gateway) homeDir() string {
	if g.HomeDir != "" {
		return g.HomeDir
	}

	return paths.HomeDir()
}

func commandError(res runner.Result, err error) string {
	text := strings.TrimSpace(res.Stderr)
	if text == "" {
		text = strings.TrimSpace(res.Stdout)
	}
	if text == "" && err != nil {
		text = err.Error()
	}

	return text
}
