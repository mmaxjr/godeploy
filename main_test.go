package main

import "testing"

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
