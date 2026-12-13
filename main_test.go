package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildArgsUsesConfiguredDockerfileAndContext(t *testing.T) {
	config := Config{
		Image:      "example/app:latest",
		Dockerfile: "deploy.Dockerfile",
		Context:    "./service",
	}
	want := []string{"build", "-f", "deploy.Dockerfile", "-t", "example/app:latest", "./service"}

	got := buildArgs(config)
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestRollbackArgsUsePreviousImageAsSource(t *testing.T) {
	config := Config{Image: "example/app:latest", PreviousImage: "example/app:stable"}
	want := []string{"tag", "example/app:stable", "example/app:latest"}
	got := rollbackArgs(config)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRollbackRejectsSameImage(t *testing.T) {
	err := validateRollback(Config{Image: "example/app:latest", PreviousImage: "example/app:latest"})
	if err == nil {
		t.Fatal("expected rollback validation error")
	}
}

func TestLoadConfigAppliesBuildDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "godeploy.json")
	if err := os.WriteFile(path, []byte(`{"image":"example/app:latest"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Dockerfile != "Dockerfile" || got.Context != "." || got.Timeout != 10 {
		t.Fatalf("got defaults %#v", got)
	}
}

func TestLoadConfigReportsMissingFile(t *testing.T) {
	_, err := loadConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("expected missing config error")
	}
	if !containsError(err.Error(), "read config") {
		t.Fatalf("got %q", err)
	}
}

func TestLoadConfigReportsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "godeploy.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !containsError(err.Error(), "parse config") {
		t.Fatalf("got %q", err)
	}
}

func containsError(message, want string) bool {
	return strings.Contains(message, want)
}

func TestCheckHealthAcceptsSuccessfulResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	if _, err := checkHealth(Config{Healthcheck: server.URL, Timeout: 1}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckHealthRejectsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if _, err := checkHealth(Config{Healthcheck: server.URL, Timeout: 1}); err == nil {
		t.Fatal("expected health check error")
	}
}

func TestCheckHealthRejectsInvalidURL(t *testing.T) {
	if _, err := checkHealth(Config{Healthcheck: "http://[::1", Timeout: 1}); err == nil {
		t.Fatal("expected invalid URL error")
	}
}
