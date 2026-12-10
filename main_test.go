package main

import (
	"os"
	"path/filepath"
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
