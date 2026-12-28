// Package app is the composition root and tray lifecycle orchestrator.
package app

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	featuregateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/feature"
	filesystemgateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/filesystem"
	githubgateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/github"
	"github.com/TheFranconianCoder/steward/internal/adapters/gateway/gui"
	misecligateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/misecli"
	portiercligateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/portiercli"
	"github.com/TheFranconianCoder/steward/internal/adapters/gateway/system"
	wailsupdateradapter "github.com/TheFranconianCoder/steward/internal/adapters/gateway/wailsupdater"
	"github.com/TheFranconianCoder/steward/internal/features/appconfig"
	"github.com/TheFranconianCoder/steward/internal/features/environment"
	"github.com/TheFranconianCoder/steward/internal/features/mise"
	"github.com/TheFranconianCoder/steward/internal/features/miseconfig"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
	"github.com/TheFranconianCoder/steward/internal/features/updates"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/paths"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
	wailsgithub "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

type runtimeDeps struct {
	mise          *mise.UseCases
	updates       *updates.UseCases
	portier       *portier.UseCases
	environment   *environment.UseCases
	appConfig     *appconfig.UseCases
	miseConfig    *miseconfig.UseCases
	notifier      *gui.StdioNotifier
	installer     *wailsupdateradapter.Adapter
	releaseSource *wailsgithub.Provider
	releaseErr    error
}

func buildRuntime(version string) runtimeDeps {
	execRunner := runner.Exec{}
	miseGateway := misecligateway.New(execRunner)
	host := system.NewEnvironment()
	notifier := gui.NewStdioNotifier()
	installer := wailsupdateradapter.New()

	githubToken := resolveGitHubToken(miseGateway)
	miseGateway.SetGitHubToken(githubToken)
	provider, providerErr := githubgateway.NewProvider(githubToken)
	var releaseChecker updates.ReleaseChecker
	if provider != nil {
		releaseChecker = githubgateway.NewReleaseChecker(provider)
	}
	updatesRepo := filesystemgateway.NewUpdatesStateRepository(paths.UpdateStateFile())
	updatesUseCases := updates.New(updates.Dependencies{
		Tools:         featuregateway.NewMiseForUpdates(miseGateway),
		Releases:      releaseChecker,
		Versions:      githubgateway.NewVersionClient(version, githubToken),
		States:        updatesRepo,
		Version:       version,
		SelfInstaller: installer,
		ReopenMarker:  system.ReopenMarker{},
		Notifier:      notifier,
		Host:          host,
	})

	miseForPortier := featuregateway.NewMiseForPortier(miseGateway)
	portierRepo := filesystemgateway.NewPortierRepository(paths.PortierConfigDir())
	portierCLI := portiercligateway.New(execRunner, miseForPortier)
	portierUseCases := portier.New(portier.Dependencies{
		Repository: portierRepo,
		CLI:        portierCLI,
		Tools:      miseForPortier,
		Browser:    system.Browser{},
		Commands:   system.NewCommandExecutor(),
		Host:       host,
	})

	miseUseCases := mise.New(mise.Dependencies{
		CLI:      miseGateway,
		Updates:  featuregateway.NewUpdatesForMise(updatesUseCases, version),
		Portier:  featuregateway.NewPortierForMise(portierUseCases),
		Notifier: notifier,
		Version:  version,
	})

	environmentUseCases := environment.New(environment.Dependencies{
		Mise:    featuregateway.NewMiseForEnvironment(miseUseCases),
		Portier: featuregateway.NewPortierForEnvironment(portierUseCases),
		Updates: featuregateway.NewUpdatesForEnvironment(updatesUseCases, version),
		Host:    host,
		Version: version,
	})

	miseConfigRepo := filesystemgateway.NewMiseConfigRepository(paths.MiseConfigDir())
	// Normalize legacy flattened settings before any mise command can read
	// the broken config and hide updates or fail upgrades.
	if _, err := miseConfigRepo.ListFiles(); err != nil {
		log.Printf("normalize mise config: %v", err)
	}
	miseConfigUseCases := miseconfig.New(miseConfigRepo)
	appConfigUseCases := appconfig.New(filesystemgateway.AppConfigStore{Path: paths.ConfigFile()}, system.AutoStart{})

	return runtimeDeps{
		mise:          miseUseCases,
		updates:       updatesUseCases,
		portier:       portierUseCases,
		environment:   environmentUseCases,
		appConfig:     appConfigUseCases,
		miseConfig:    miseConfigUseCases,
		notifier:      notifier,
		installer:     installer,
		releaseSource: provider,
		releaseErr:    providerErr,
	}
}

func resolveGitHubToken(miseGateway *misecligateway.Gateway) string {
	if miseGateway != nil && miseGateway.FindBinary() != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		token, err := miseGateway.GitHubToken(ctx)
		cancel()
		if err == nil {
			return token
		}
		log.Printf("resolve GitHub token via mise: %v", err)

		ctx, cancel = context.WithTimeout(context.Background(), 8*time.Second)
		token, err = miseGateway.GitHubAuthToken(ctx)
		cancel()
		if err == nil {
			return token
		}
		log.Printf("resolve GitHub token via gh: %v", err)
	}
	for _, key := range []string{"MISE_GITHUB_TOKEN", "GITHUB_API_TOKEN", "GITHUB_TOKEN", "GH_TOKEN"} {
		if token := strings.TrimSpace(os.Getenv(key)); token != "" {
			return token
		}
	}

	return ""
}
