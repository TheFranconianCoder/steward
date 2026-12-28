package system

import (
	"context"

	"github.com/TheFranconianCoder/steward/internal/features/portier"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
)

// CommandExecutor runs external commands with the framework runner.
type CommandExecutor struct {
	Runner runner.Runner
}

// NewCommandExecutor creates the production command executor.
func NewCommandExecutor() CommandExecutor {
	return CommandExecutor{Runner: runner.Exec{}}
}

// Run executes a command and maps its result to the use-case boundary.
func (c CommandExecutor) Run(ctx context.Context, dir, name string, args ...string) (portier.CommandResult, error) {
	res, err := c.Runner.Run(ctx, dir, nil, name, args...)

	return portier.CommandResult{Stdout: res.Stdout, Stderr: res.Stderr, ExitCode: res.ExitCode}, err
}
