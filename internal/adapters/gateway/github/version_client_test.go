package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVersionExists(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/tags/v0.2.0", "/releases/tags/0.1.0":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &VersionClient{HTTP: server.Client(), APIURL: server.URL + "/releases/latest", Version: "0.1.0"}
	if !client.VersionExists(context.Background(), "0.1.0") {
		t.Fatal("expected exact tag match")
	}
	if !client.VersionExists(context.Background(), "0.2.0") {
		t.Fatal("expected v-prefixed tag match")
	}
	if client.VersionExists(context.Background(), "0.3.0") {
		t.Fatal("missing tag must not verify")
	}
	if client.VersionExists(context.Background(), "../bad") {
		t.Fatal("invalid version must not verify")
	}
}

func TestVersionExistsSendsGitHubToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer ghp_secret" {
			t.Errorf("Authorization = %q", got)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewVersionClient("0.1.0", " ghp_secret ")
	client.HTTP = server.Client()
	client.APIURL = server.URL + "/releases/latest"
	if !client.VersionExists(context.Background(), "0.1.0") {
		t.Fatal("expected tag match")
	}
}
