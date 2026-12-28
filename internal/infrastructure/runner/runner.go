// Package runner wraps external command execution behind a small interface so
// mise, Portier and update checks can be tested without the real binaries.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Result is the captured output of one command.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Runner executes one command and captures stdout and stderr.
type Runner interface {
	Run(ctx context.Context, dir string, env map[string]string, name string, args ...string) (Result, error)
}

// Exec is the production runner.
type Exec struct{}

// Run executes name with args. A non-zero exit status returns both the result
// and an error.
func (Exec) Run(ctx context.Context, dir string, env map[string]string, name string, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	if len(env) > 0 {
		cmd.Env = mergeEnv(os.Environ(), env)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		result.ExitCode = exitErr.ExitCode()
	} else if err != nil {
		result.ExitCode = -1
	}

	return result, err
}

func mergeEnv(base []string, overlay map[string]string) []string {
	keys := make(map[string]bool, len(overlay))
	for key := range overlay {
		keys[key] = true
	}
	out := make([]string, 0, len(base)+len(overlay))
	for _, item := range base {
		key, _, _ := strings.Cut(item, "=")
		if keys[key] {
			continue
		}
		out = append(out, item)
	}
	for key, value := range overlay {
		out = append(out, fmt.Sprintf("%s=%s", key, value))
	}

	return out
}
