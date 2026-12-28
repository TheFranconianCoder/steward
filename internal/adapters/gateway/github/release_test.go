package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	wailsgithub "github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

func TestReleaseCheckerMapsGitHubRelease(t *testing.T) {
	assetName := "steward-linux-amd64"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/steward/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"html_url":     "https://example.invalid/release",
				"body":         "changes",
				"published_at": "2026-12-24T00:00:00Z",
				"assets": []map[string]any{
					{"name": assetName, "browser_download_url": "https://example.invalid/" + assetName},
					{"name": "SHA256SUMS", "browser_download_url": "https://example.invalid/SHA256SUMS"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	provider, err := wailsgithub.New(wailsgithub.Config{
		Repository: "test/steward",
		BaseURL:    server.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	checker := &ReleaseChecker{
		Provider: provider,
		Platform: func() (string, string) { return "linux", "amd64" },
	}
	info, err := checker.Check(context.Background(), "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if info == nil {
		t.Fatal("expected release info")
	}
	if info.Version != "0.2.0" || info.Notes != "changes" || info.AssetName != assetName {
		t.Fatalf("unexpected release info: %+v", info)
	}
	if info.ReleaseURL != "https://example.invalid/release" {
		t.Fatalf("release url = %q", info.ReleaseURL)
	}
	if info.PublishedAt.Format("2006-01-02") != "2026-12-24" {
		t.Fatalf("publishedAt = %v", info.PublishedAt)
	}
}
