package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReleaseSourceDefaultsToGitHub(t *testing.T) {
	t.Setenv(releaseAPIBaseURLEnv, "")
	t.Setenv(releaseDownloadBaseURLEnv, "")

	if got := releaseAPIBaseURL(); got != defaultReleaseAPIBaseURL {
		t.Fatalf("release API base URL = %q, want %q", got, defaultReleaseAPIBaseURL)
	}
	if got := releaseAssetDownloadURL("archive.tar.gz", "v1.2.3", "https://github.example/archive.tar.gz"); got != "https://github.example/archive.tar.gz" {
		t.Fatalf("fallback download URL = %q", got)
	}
}

func TestReleaseSourceOverridesGitHub(t *testing.T) {
	t.Setenv(releaseAPIBaseURLEnv, "https://mirror.example/api/")
	t.Setenv(releaseDownloadBaseURLEnv, "https://mirror.example/releases/")

	if got := releaseAPIBaseURL(); got != "https://mirror.example/api" {
		t.Fatalf("release API base URL = %q", got)
	}
	if got := releaseAssetDownloadURL("multica-cli-1.2.3-linux-amd64.tar.gz", "v1.2.3", "https://github.example/archive.tar.gz"); got != "https://mirror.example/releases/v1.2.3/multica-cli-1.2.3-linux-amd64.tar.gz" {
		t.Fatalf("mirror download URL = %q", got)
	}
}

func TestFetchLatestReleaseUsesConfiguredAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/releases/latest" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(GitHubRelease{TagName: "v9.8.7"})
	}))
	defer server.Close()
	t.Setenv(releaseAPIBaseURLEnv, server.URL)

	got, err := FetchLatestRelease("owner/repo")
	if err != nil {
		t.Fatalf("FetchLatestRelease() error = %v", err)
	}
	if got.TagName != "v9.8.7" {
		t.Fatalf("release tag = %q, want v9.8.7", got.TagName)
	}
}

func TestReleaseRepoForServer(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantRepo string
		wantErr  bool
	}{
		{name: "owner/repo", body: `{"release_repo":"owner/repo"}`, wantRepo: "owner/repo"},
		{name: "surrounding whitespace", body: `{"release_repo":" owner/repo "}`, wantRepo: "owner/repo"},
		{name: "missing field", body: `{}`, wantErr: true},
		{name: "not an owner/repo", body: `{"release_repo":"https://github.com/owner/repo"}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/config" {
					http.NotFound(w, r)
					return
				}
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			got, err := ReleaseRepoForServer(server.URL + "/")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ReleaseRepoForServer() = %q, want an error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ReleaseRepoForServer() error = %v", err)
			}
			if got != tt.wantRepo {
				t.Fatalf("ReleaseRepoForServer() = %q, want %q", got, tt.wantRepo)
			}
		})
	}
}

func TestReleaseRepoForServerRequiresAServer(t *testing.T) {
	if _, err := ReleaseRepoForServer(""); err == nil {
		t.Fatal("ReleaseRepoForServer() with no server must fail instead of guessing a repository")
	}
}
