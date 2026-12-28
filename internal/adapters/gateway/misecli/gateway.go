// Package misecli translates the mise feature's outgoing CLI boundary into
// mise process invocations.
package misecli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
)

// Gateway talks to one mise installation through its CLI.
type Gateway struct {
	Runner   runner.Runner
	HomeDir  string
	DataDir  string
	LookPath func(string) (string, error)

	githubToken string
}

// SetGitHubToken supplies one resolved token to every mise invocation so mise
// backends authenticate even when their credential helper cannot run.
func (g *Gateway) SetGitHubToken(token string) {
	g.githubToken = strings.TrimSpace(token)
}

// New returns a gateway bound to the current user environment.
func New(r runner.Runner) *Gateway {
	return &Gateway{
		Runner:   r,
		HomeDir:  paths.HomeDir(),
		DataDir:  os.Getenv("MISE_DATA_DIR"),
		LookPath: exec.LookPath,
	}
}

// FindBinary returns an executable mise path or an empty string.
func (g *Gateway) FindBinary() string {
	candidates := []string{
		os.Getenv("STEWARD_MISE_BIN"),
		os.Getenv("__MISE_EXE"),
		os.Getenv("MISE_EXE"),
	}
	if g.LookPath != nil {
		if found, err := g.LookPath("mise"); err == nil && found != "" {
			candidates = append(candidates, found)
		}
	}
	home := g.HomeDir
	if home == "" {
		home = paths.HomeDir()
	}
	candidates = append(candidates,
		filepath.Join(home, ".local", "bin", "mise"),
		filepath.Join(home, ".local", "share", "mise", "shims", "mise"),
		filepath.Join(home, "bin", "mise"),
		"/usr/local/bin/mise",
		"/opt/homebrew/bin/mise",
	)
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return candidate
		}
	}

	return ""
}

// Run executes mise from the user's home directory so project configs never
// influence global commands.
func (g *Gateway) run(ctx context.Context, args ...string) (runner.Result, error) {
	return g.runEnv(ctx, nil, args...)
}

func (g *Gateway) runEnv(ctx context.Context, env map[string]string, args ...string) (runner.Result, error) {
	bin := g.FindBinary()
	if bin == "" {
		return runner.Result{}, errors.New("mise is not installed")
	}
	dir := g.HomeDir
	if dir == "" {
		dir = paths.HomeDir()
	}
	if g.githubToken != "" {
		merged := make(map[string]string, len(env)+2)
		maps.Copy(merged, env)
		merged["MISE_GITHUB_TOKEN"] = g.githubToken
		merged["GITHUB_TOKEN"] = g.githubToken
		env = merged
	}

	return g.Runner.Run(ctx, dir, env, bin, args...)
}

func commandResult(res runner.Result) mise.CommandResult {
	return mise.CommandResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}
}

// GitHubToken resolves the configured GitHub token through mise's token
// sources, including environment variables, credential_command and CLI logins.
func (g *Gateway) GitHubToken(ctx context.Context) (string, error) {
	res, err := g.run(ctx, "token", "github", "--raw")
	if err != nil {
		return "", fmt.Errorf("mise token github: %w", stderrOr(res.Stderr, err))
	}
	token := strings.TrimSpace(res.Stdout)
	if token == "" {
		return "", errors.New("mise token github returned no token")
	}

	return token, nil
}

// GitHubAuthToken asks the gh CLI for its active github.com token through
// mise's environment. This covers systems where gh is mise-managed and the
// global credential_command cannot resolve the shim.
func (g *Gateway) GitHubAuthToken(ctx context.Context) (string, error) {
	res, err := g.run(ctx, "exec", "--", "gh", "auth", "token", "--hostname", "github.com")
	if err != nil {
		if ghPath := g.findGH(); ghPath != "" {
			dir := g.HomeDir
			if dir == "" {
				dir = paths.HomeDir()
			}
			if fallback, fallbackErr := g.Runner.Run(ctx, dir, nil, ghPath, "auth", "token", "--hostname", "github.com"); fallbackErr == nil {
				if token := strings.TrimSpace(fallback.Stdout); token != "" {
					return token, nil
				}
			}
		}

		return "", fmt.Errorf("gh auth token: %w", stderrOr(res.Stderr, err))
	}
	token := strings.TrimSpace(res.Stdout)
	if token == "" {
		return "", errors.New("gh auth token returned no token")
	}

	return token, nil
}

func (g *Gateway) findGH() string {
	if g.LookPath != nil {
		if found, err := g.LookPath("gh"); err == nil && found != "" {
			return found
		}
	}
	home := g.HomeDir
	if home == "" {
		home = paths.HomeDir()
	}
	candidates := []string{
		filepath.Join(home, ".local", "bin", "gh"),
		filepath.Join(home, ".local", "share", "mise", "shims", "gh"),
		filepath.Join(home, "bin", "gh"),
		"/usr/local/bin/gh",
		"/opt/homebrew/bin/gh",
		"/usr/bin/gh",
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return candidate
		}
	}

	return ""
}

// Version returns the installed mise version string.
func (g *Gateway) Version(ctx context.Context) (string, error) {
	res, err := g.run(ctx, "--version")
	if err != nil {
		return "", fmt.Errorf("mise --version: %w", stderrOr(res.Stderr, err))
	}
	fields := strings.Fields(res.Stdout)
	if len(fields) == 0 {
		return "", errors.New("mise --version returned no version")
	}

	return fields[0], nil
}

// Install runs mise's official installer for the current platform.
func (g *Gateway) Install(ctx context.Context) (mise.CommandResult, error) {
	if runtime.GOOS == "windows" {
		script := `irm https://mise.run | iex`
		res, err := g.Runner.Run(ctx, "", nil, "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)

		return commandResult(res), err
	}
	script := `if command -v curl >/dev/null 2>&1; then curl -fsSL https://mise.run | sh; else wget -qO- https://mise.run | sh; fi`
	res, err := g.Runner.Run(ctx, "", nil, "sh", "-c", script)

	return commandResult(res), err
}

// ListGlobal returns the requested and installed records from the global config.
func (g *Gateway) ListGlobal(ctx context.Context) (map[string][]mise.ToolRecord, error) {
	res, err := g.run(ctx, "ls", "--json", "--global")
	if err != nil {
		return nil, fmt.Errorf("mise ls: %w", stderrOr(res.Stderr, err))
	}

	return decodeLs(res.Stdout)
}

// ListInstalledAll returns every installed tool record known to mise.
func (g *Gateway) ListInstalledAll(ctx context.Context) (map[string][]mise.ToolRecord, error) {
	res, err := g.run(ctx, "ls", "--json", "--installed")
	if err != nil {
		return nil, fmt.Errorf("mise ls --installed: %w", stderrOr(res.Stderr, err))
	}

	return decodeLs(res.Stdout)
}

type rawSource struct {
	Type string `json:"type"`
	Path string `json:"path"`
}

type rawToolRecord struct {
	Version          string     `json:"version"`
	RequestedVersion string     `json:"requested_version"`
	InstallPath      string     `json:"install_path"`
	Source           *rawSource `json:"source"`
	Installed        bool       `json:"installed"`
	Active           bool       `json:"active"`
}

func mapRawSource(raw *rawSource) *mise.Source {
	if raw == nil {
		return nil
	}

	return &mise.Source{Type: raw.Type, Path: raw.Path}
}

func decodeLs(stdout string) (map[string][]mise.ToolRecord, error) {
	if strings.TrimSpace(stdout) == "" {
		return map[string][]mise.ToolRecord{}, nil
	}
	var raw map[string][]rawToolRecord
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return nil, fmt.Errorf("decode mise ls output: %w", err)
	}
	out := make(map[string][]mise.ToolRecord, len(raw))
	for name, items := range raw {
		records := make([]mise.ToolRecord, 0, len(items))
		for _, item := range items {
			records = append(records, mise.ToolRecord{
				Version:          item.Version,
				RequestedVersion: item.RequestedVersion,
				InstallPath:      item.InstallPath,
				Source:           mapRawSource(item.Source),
				Installed:        item.Installed,
				Active:           item.Active,
			})
		}
		out[name] = records
	}

	return out, nil
}

type rawOutdated struct {
	Name      string     `json:"name"`
	Requested string     `json:"requested"`
	Current   *string    `json:"current"`
	Bump      *string    `json:"bump"`
	Latest    string     `json:"latest"`
	Source    *rawSource `json:"source"`
}

// OutdatedGlobal returns outdated tools from the global config, sorted by name.
// --bump also catches exact pinned versions that have a newer release outside
// their configured range.
func (g *Gateway) OutdatedGlobal(ctx context.Context) ([]mise.Outdated, error) {
	return g.outdatedGlobal(ctx, nil)
}

// OutdatedGlobalFresh refreshes the mirror data for every global tool, then
// supplements release-age-excluded tools from upstream directly. Checking all
// tools upstream can take minutes and hit API limits; only excluded tools can
// bypass the mirror's release lag without being held back by release age.
func (g *Gateway) OutdatedGlobalFresh(ctx context.Context) ([]mise.Outdated, error) {
	baseline, err := g.outdatedGlobal(ctx, freshCacheEnv())
	if err != nil {
		return nil, err
	}
	excluded, err := g.minimumReleaseAgeExcludes(ctx)
	if err != nil {
		log.Printf("mise settings for fresh update check: %v", err)

		return baseline, nil //nolint:nilerr // mirror results remain useful when settings cannot be read
	}
	if len(excluded) == 0 {
		return baseline, nil
	}
	upstream, err := g.outdatedGlobalFor(ctx, freshUpstreamEnv(), excluded...)
	if err != nil {
		log.Printf("mise upstream supplement for fresh update check: %v", err)

		return baseline, nil //nolint:nilerr // mirror results remain useful when the upstream supplement fails
	}

	return mergeOutdated(baseline, upstream), nil
}

// freshCacheEnv bypasses mise's local remote-version cache while keeping the
// versions host mirror for broad, fast checks.
func freshCacheEnv() map[string]string {
	return map[string]string{"MISE_FETCH_REMOTE_VERSIONS_CACHE": "0"}
}

// freshUpstreamEnv bypasses mise's remote version cache and versions host
// mirror so user-triggered lookups see upstream releases immediately.
func freshUpstreamEnv() map[string]string {
	env := freshCacheEnv()
	env["MISE_USE_VERSIONS_HOST"] = "false"

	return env
}

func (g *Gateway) outdatedGlobal(ctx context.Context, env map[string]string) ([]mise.Outdated, error) {
	return g.outdatedGlobalFor(ctx, env)
}

func (g *Gateway) outdatedGlobalFor(ctx context.Context, env map[string]string, tools ...string) ([]mise.Outdated, error) {
	args := make([]string, 0, 5+len(tools))
	args = append(args, "outdated", "--json", "--global", "--bump", "-q")
	args = append(args, tools...)
	res, err := g.runEnv(ctx, env, args...)
	if err != nil {
		return nil, fmt.Errorf("mise outdated: %w", stderrOr(res.Stderr, err))
	}
	if strings.TrimSpace(res.Stdout) == "" {
		return []mise.Outdated{}, nil
	}
	var raw map[string]rawOutdated
	if err := json.Unmarshal([]byte(res.Stdout), &raw); err != nil {
		return nil, fmt.Errorf("decode mise outdated output: %w", err)
	}
	out := make([]mise.Outdated, 0, len(raw))
	for name, item := range raw {
		if item.Name == "" {
			item.Name = name
		}
		out = append(out, mise.Outdated{
			Name:      item.Name,
			Requested: item.Requested,
			Current:   item.Current,
			Bump:      item.Bump,
			Latest:    item.Latest,
			Source:    mapRawSource(item.Source),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })

	return out, nil
}

func (g *Gateway) minimumReleaseAgeExcludes(ctx context.Context) ([]string, error) {
	res, err := g.run(ctx, "settings", "--json")
	if err != nil {
		return nil, fmt.Errorf("mise settings: %w", stderrOr(res.Stderr, err))
	}
	if strings.TrimSpace(res.Stdout) == "" {
		return nil, nil
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(res.Stdout), &raw); err != nil {
		return nil, fmt.Errorf("decode mise settings output: %w", err)
	}

	return stringList(raw["minimum_release_age_excludes"]), nil
}

func stringList(value any) []string {
	var values []string
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			if text, ok := item.(string); ok {
				values = append(values, text)
			}
		}
	case string:
		values = strings.Split(typed, ",")
	}
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}

	return out
}

func mergeOutdated(base, extra []mise.Outdated) []mise.Outdated {
	byName := make(map[string]mise.Outdated, len(base)+len(extra))
	for _, item := range base {
		byName[item.Name] = item
	}
	for _, item := range extra {
		byName[item.Name] = item
	}
	out := make([]mise.Outdated, 0, len(byName))
	for _, item := range byName {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })

	return out
}

// Upgrade upgrades one tool or every global tool when tool is empty.
// --bump is required for exact pinned versions so mise can move past them.
// A single named tool uses the upstream supplement so a just-published release
// installs immediately; update-all stays on the fast mirror path.
func (g *Gateway) Upgrade(ctx context.Context, tool string) (mise.CommandResult, error) {
	trimmed := strings.TrimSpace(tool)
	args := make([]string, 0, 6)
	args = append(args, "up", "--global", "--yes", "--bump", "-q")
	env := freshCacheEnv()
	if trimmed != "" {
		args = append(args, trimmed)
		env = freshUpstreamEnv()
	}
	res, err := g.runEnv(ctx, env, args...)

	return commandResult(res), err
}

// UseGlobal records spec in the global config and installs it.
func (g *Gateway) UseGlobal(ctx context.Context, spec string) (mise.CommandResult, error) {
	res, err := g.run(ctx, "use", "--global", "--yes", spec)

	return commandResult(res), err
}

// Which resolves a tool's active executable through mise.
func (g *Gateway) Which(ctx context.Context, tool string) (string, error) {
	res, err := g.run(ctx, "which", tool)
	if err != nil {
		return "", fmt.Errorf("mise which %s: %w", tool, stderrOr(res.Stderr, err))
	}
	lines := strings.SplitSeq(strings.TrimSpace(res.Stdout), "\n")
	for line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			return line, nil
		}
	}

	return "", fmt.Errorf("mise which %s returned no path", tool)
}

func stderrOr(stderr string, err error) error {
	text := strings.TrimSpace(stderr)
	if text != "" {
		return errors.New(text)
	}

	return err
}
