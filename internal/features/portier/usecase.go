package portier

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// UseCases exposes Portier config, manifest, install and runtime use cases.
type UseCases struct {
	repo     ConfigRepository
	cli      CLI
	tools    ToolResolver
	browser  Browser
	commands CommandExecutor
	host     Host
}

// New creates the Portier use cases around its gateways.
func New(deps Dependencies) *UseCases {
	return &UseCases{
		repo:     deps.Repository,
		cli:      deps.CLI,
		tools:    deps.Tools,
		browser:  deps.Browser,
		commands: deps.Commands,
		host:     deps.Host,
	}
}

// FindBinary resolves portier from PATH, mise or common install locations.
func (u *UseCases) FindBinary(ctx context.Context) string {
	return u.cli.FindBinary(ctx)
}

// Version returns the installed Portier CLI version.
func (u *UseCases) Version(ctx context.Context) (string, error) {
	return u.cli.Version(ctx)
}

// GetStatus returns installed state and, when the daemon is reachable, app states.
func (u *UseCases) GetStatus(ctx context.Context) Status {
	paths := u.repo.Paths()
	status := Status{
		ConfigPath: paths.ConfigPath,
		AppsDir:    paths.AppsDir,
		Apps:       []StatusApp{},
	}
	binary := u.cli.FindBinary(ctx)
	if binary == "" {
		return status
	}
	status.Installed = true
	status.Binary = binary
	runtime, err := u.cli.Status(ctx)
	if err != nil {
		status.Error = err.Error()

		return status
	}
	status.DaemonRunning = true
	status.Version = runtime.Version
	status.Apps = append(status.Apps, runtime.Apps...)
	sort.Slice(status.Apps, func(i, j int) bool { return status.Apps[i].Name < status.Apps[j].Name })

	return status
}

// Install installs Portier through mise's github backend.
func (u *UseCases) Install(ctx context.Context) error {
	if u.tools == nil || !u.tools.Installed() {
		return errors.New("mise is required to install Portier")
	}
	res, err := u.tools.UseGlobal(ctx, installSpec)
	if err != nil {
		return errors.New(commandError(res, err))
	}
	if u.cli.FindBinary(ctx) == "" {
		return errors.New("Portier was requested through mise, but the portier binary is not available yet; open a new shell or run mise install") //nolint:staticcheck // user-facing message names Portier
	}

	return nil
}

// GetConfig returns the editable Portier daemon config.
func (u *UseCases) GetConfig() Config {
	return u.repo.LoadConfig()
}

// SaveConfig validates and writes Portier's config.yaml.
func (u *UseCases) SaveConfig(cfg Config) (Config, error) {
	if err := ValidateConfig(cfg); err != nil {
		return Config{}, err
	}

	return u.repo.SaveConfig(cfg)
}

// ListApps lists editable Portier app manifests.
func (u *UseCases) ListApps() ([]App, error) {
	return u.repo.ListApps()
}

// SaveApp writes one Portier app manifest.
func (u *UseCases) SaveApp(app App) (App, error) {
	if err := ValidateApp(app); err != nil {
		return App{}, err
	}

	return u.repo.SaveApp(app)
}

// DeleteApp removes one Portier app manifest.
func (u *UseCases) DeleteApp(path string) error {
	return u.repo.DeleteApp(path)
}

// RegisterManifest registers an existing manifest file with the running daemon.
func (u *UseCases) RegisterManifest(ctx context.Context, manifestPath string) (string, error) {
	if u.cli.FindBinary(ctx) == "" {
		return "", errors.New("portier is not installed")
	}

	return u.cli.RegisterManifest(ctx, manifestPath)
}

// RegisterApp writes a temporary manifest and lets Portier register it.
func (u *UseCases) RegisterApp(ctx context.Context, app App) (string, error) {
	if err := ValidateApp(app); err != nil {
		return "", err
	}
	if app.Contract == 0 {
		app.Contract = 1
	}

	return u.cli.RegisterApp(ctx, app)
}

// Control starts, stops or restarts a Portier app.
func (u *UseCases) Control(ctx context.Context, action, name string) (string, error) {
	if action != "start" && action != "stop" && action != "restart-app" {
		return "", fmt.Errorf("unsupported Portier action %q", action)
	}
	if !nameRE.MatchString(name) {
		return "", fmt.Errorf("invalid app name %q", name)
	}
	if u.cli.FindBinary(ctx) == "" {
		return "", errors.New("portier is not installed")
	}

	return u.cli.Control(ctx, action, name)
}

// RestartDaemon asks the running Portier daemon to restart.
func (u *UseCases) RestartDaemon(ctx context.Context) error {
	if u.cli.FindBinary(ctx) == "" {
		return errors.New("portier is not installed")
	}
	res, err := u.cli.Restart(ctx)
	if err != nil {
		return errors.New(outputOrError(res.Stdout, res.Stderr, err))
	}

	return nil
}

// OpenApp starts an app if needed and opens its stable loopback URL.
func (u *UseCases) OpenApp(ctx context.Context, name string) (string, error) {
	status := u.GetStatus(ctx)
	if !status.Installed {
		return "", errors.New("portier is not installed")
	}
	var origin string
	running := false
	for _, app := range status.Apps {
		if app.Name == name {
			origin = app.Origin
			running = app.State == "running"

			break
		}
	}
	apps, err := u.ListApps()
	if err != nil {
		return "", err
	}
	openPath := "/"
	foundManifest := false
	for _, app := range apps {
		if app.Name == name {
			openPath = app.OpenPath
			foundManifest = true

			break
		}
	}
	if !foundManifest {
		return "", fmt.Errorf("no Portier app %q", name)
	}
	if origin == "" {
		return "", fmt.Errorf("Portier has no origin for %q yet", name) //nolint:staticcheck // user-facing message names Portier
	}
	if !running {
		if _, err := u.Control(ctx, "start", name); err != nil {
			// Opening the origin can still start a lazy app; keep the URL open path.
			_ = err
		}
	}
	if openPath == "" {
		openPath = "/"
	}
	if !strings.HasPrefix(openPath, "/") {
		openPath = "/" + openPath
	}
	url := "http://" + origin + openPath
	if err := u.browser.Open(url); err != nil {
		return url, err
	}

	return url, nil
}

func commandError(res CommandResult, err error) string {
	text := strings.TrimSpace(res.Stderr)
	if text == "" {
		text = strings.TrimSpace(res.Stdout)
	}
	if text == "" && err != nil {
		text = err.Error()
	}

	return text
}

func outputOrError(stdout, stderr string, err error) string {
	if text := combinedOutput(stdout, stderr); text != "" {
		return text
	}
	if err != nil {
		return err.Error()
	}

	return "unknown error"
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

// CheckNativeTool reports whether the tool ships a native Portier install
// command that Steward should use instead of a generic manifest.
func (u *UseCases) CheckNativeTool(ctx context.Context, tool string) (bool, error) {
	_, ok := u.nativeToolCommand(ctx, tool)

	return ok, nil
}

// nativeToolCommand probes a mise tool for a native Portier install command
// (Cobra/flag help mentioning --mise-tool and --no-open).
func (u *UseCases) nativeToolCommand(ctx context.Context, tool string) (string, bool) {
	if u.tools == nil || u.commands == nil || u.host == nil {
		return "", false
	}
	exe, err := u.tools.Which(ctx, tool)
	if err != nil || strings.TrimSpace(exe) == "" {
		return "", false
	}
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	res, runErr := u.commands.Run(probeCtx, u.host.HomeDir(), exe, "install", "--help")
	if runErr != nil && res.Stdout == "" && res.Stderr == "" {
		return "", false
	}
	out := res.Stdout + "\n" + res.Stderr
	if strings.Contains(out, "--mise-tool") && strings.Contains(out, "--mise") && strings.Contains(out, "--no-open") {
		return exe, true
	}

	return "", false
}

// RegisterTool creates a mise-runner Portier app for a tool and registers it
// with the running daemon. Native Portier tools are registered through their
// own `<tool> install` command so app-specific args and state pointers stay
// authoritative.
func (u *UseCases) RegisterTool(ctx context.Context, toolName, appName string, args []string, mode string) (RegisterToolResult, error) {
	toolName = strings.TrimSpace(toolName)
	appName = strings.TrimSpace(appName)
	if appName == "" {
		appName = toolName
	}
	mode = strings.TrimSpace(mode)
	if mode == "" {
		mode = "lazy"
	}
	cleanArgs := make([]string, 0, len(args))
	for _, arg := range args {
		if arg = strings.TrimSpace(arg); arg != "" {
			cleanArgs = append(cleanArgs, arg)
		}
	}

	app := App{
		Name:      appName,
		Contract:  1,
		Runner:    "mise",
		Mise:      &MiseRunner{Tool: toolName},
		Args:      cleanArgs,
		Mode:      mode,
		Transport: "auto",
		Health:    "/api/v1/status",
		Quit:      "/api/v1/quit",
		OpenPath:  "/",
		Env:       []KeyValue{},
	}
	result := RegisterToolResult{}
	if exe, native := u.nativeToolCommand(ctx, toolName); native {
		nativeArgs := []string{
			"install",
			"--mise", "--mise-tool", toolName,
			"--name", appName,
			"--mode", mode,
			"--no-open",
		}
		if miseBin := u.tools.Binary(); miseBin != "" {
			nativeArgs = append(nativeArgs, "--mise-bin", miseBin)
		}
		res, nativeErr := u.commands.Run(ctx, u.host.HomeDir(), exe, nativeArgs...)
		result.Output = combinedOutput(res.Stdout, res.Stderr)
		if nativeErr != nil {
			result.Error = outputOrError(res.Stdout, res.Stderr, nativeErr)
		} else {
			result.Success = true
		}
	} else {
		if u.tools != nil {
			if miseBin := u.tools.Binary(); miseBin != "" {
				app.Mise.Bin = miseBin
			}
		}
		output, regErr := u.RegisterApp(ctx, app)
		result.Output = output
		if regErr != nil {
			result.Error = regErr.Error()
		} else {
			result.Success = true
		}
	}
	if apps, listErr := u.ListApps(); listErr == nil {
		for i := range apps {
			if apps[i].Name == appName {
				saved := apps[i]
				result.App = &saved

				break
			}
		}
	}

	return result, nil
}
