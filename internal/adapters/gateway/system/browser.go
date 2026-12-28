package system

import "github.com/TheFranconianCoder/steward/internal/infrastructure/openurl"

// Browser opens external URLs with the platform's default handler.
type Browser struct{}

// OpenURL opens a URL for controller use-case actions.
func (Browser) OpenURL(rawURL string) error { return openurl.Open(rawURL) }

// Open opens a URL for Portier app launches.
func (Browser) Open(rawURL string) error { return openurl.Open(rawURL) }
