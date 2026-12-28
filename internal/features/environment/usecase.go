package environment

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// UseCases exposes environment summary and mise installation use cases.
type UseCases struct {
	deps Dependencies
}

// New creates the environment use cases around injected gateways.
func New(deps Dependencies) *UseCases {
	return &UseCases{deps: deps}
}

// GetAppInfo returns the current environment and install method.
func (u *UseCases) GetAppInfo() (AppInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	return u.appInfo(ctx), nil
}

func (u *UseCases) appInfo(ctx context.Context) AppInfo {
	host := u.deps.Host
	info := AppInfo{
		Version:        u.deps.Version,
		Executable:     host.ExecutablePath(),
		ConfigPath:     host.ConfigPath(),
		ConfigExists:   host.ConfigExists(),
		MiseInstalled:  u.deps.Mise.Installed(),
		MiseInstallURL: u.deps.Mise.InstallURL(),
		TrayManaged:    host.TrayManaged(),
		OS:             host.OS(),
		Arch:           host.Arch(),
	}
	if u.deps.Updates != nil {
		info.ReleaseVerified = u.deps.Updates.ReleaseVerified()
	}
	if info.MiseInstalled {
		if version, err := u.deps.Mise.Version(ctx); err == nil {
			info.MiseVersion = version
		}
	}
	if binary, version := u.deps.Portier.RuntimeInfo(ctx); binary != "" {
		info.PortierInstalled = true
		info.PortierBinary = binary
		info.PortierVersion = version
	}

	return info
}

// InstallMise runs the official mise installer and returns the refreshed info.
func (u *UseCases) InstallMise() (AppInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	res, err := u.deps.Mise.Install(ctx)
	if err != nil {
		return u.appInfo(ctx), fmt.Errorf("mise installation failed: %s", outputOrError(res.Stdout, res.Stderr, err))
	}
	if !u.deps.Mise.Installed() {
		return u.appInfo(ctx), fmt.Errorf("mise installer finished, but mise was not found on PATH: %s", outputOrError(res.Stdout, res.Stderr, nil))
	}

	return u.appInfo(ctx), nil
}

func outputOrError(stdout, stderr string, err error) string {
	parts := make([]string, 0, 2)
	if text := strings.TrimSpace(stdout); text != "" {
		parts = append(parts, text)
	}
	if text := strings.TrimSpace(stderr); text != "" {
		parts = append(parts, text)
	}
	if output := strings.Join(parts, "\n"); output != "" {
		return output
	}
	if err != nil {
		return err.Error()
	}

	return "unknown error"
}
