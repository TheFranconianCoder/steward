package github

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// VersionClient checks whether a released version has a GitHub tag.
type VersionClient struct {
	HTTP    *http.Client
	APIURL  string
	Version string
	Token   string
}

// NewVersionClient builds a client for Steward's GitHub releases.
func NewVersionClient(version, token string) *VersionClient {
	return &VersionClient{
		HTTP:    &http.Client{Timeout: 30 * time.Second},
		APIURL:  ReleasesAPI,
		Version: version,
		Token:   strings.TrimSpace(token),
	}
}

// VersionExists reports whether the exact version has a GitHub release tag.
// It only returns true after a 200 response, so a local build is never labeled
// as a GitHub release.
func (c *VersionClient) VersionExists(ctx context.Context, version string) bool {
	version = strings.TrimSpace(strings.TrimPrefix(version, "v"))
	if version == "" || strings.ContainsAny(version, "/\\ ") {
		return false
	}
	base := strings.TrimSuffix(strings.TrimSpace(c.APIURL), "/latest")
	if base == "" || base == c.APIURL {
		base = "https://api.github.com/repos/" + Repo + "/releases"
	}
	for _, tag := range []string{"v" + version, version} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/tags/"+url.PathEscape(tag), nil)
		if err != nil {
			return false
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "steward/"+version)
		if c.Token != "" {
			req.Header.Set("Authorization", "Bearer "+c.Token)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return false
		}
		_, copyErr := io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		closeErr := resp.Body.Close()
		if copyErr != nil || closeErr != nil {
			return false
		}
		if resp.StatusCode == http.StatusOK {
			return true
		}
		if resp.StatusCode != http.StatusNotFound {
			return false
		}
	}

	return false
}
