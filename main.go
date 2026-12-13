package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Config struct {
	Image         string `json:"image"`
	PreviousImage string `json:"previous_image"`
	Dockerfile    string `json:"dockerfile"`
	Context       string `json:"context"`
	Healthcheck   string `json:"healthcheck"`
	Timeout       int    `json:"timeout_seconds"`
}

func main() {
	configPath := flag.String("config", "godeploy.json", "configuration file")
	dryRun := flag.Bool("dry-run", false, "show commands without running Docker")
	flag.Parse()

	if flag.NArg() != 1 {
		usage()
		os.Exit(2)
	}

	config, err := loadConfig(*configPath)
	if err != nil {
		fatal(err)
	}

	switch flag.Arg(0) {
	case "validate":
		validate(config, true)
	case "build":
		validate(config, !*dryRun)
		args := buildArgs(config)
		if *dryRun {
			fmt.Printf("dry run: docker %s\n", strings.Join(args, " "))
			return
		}
		run("docker", args...)
	case "rollback":
		if err := validateRollback(config); err != nil {
			fatal(err)
		}
		args := rollbackArgs(config)
		if *dryRun {
			fmt.Printf("dry run: docker %s\n", strings.Join(args, " "))
			return
		}
		run("docker", args...)
	case "health":
		health(config)
	default:
		usage()
		os.Exit(2)
	}
}

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	config := Config{Dockerfile: "Dockerfile", Context: ".", Timeout: 10}
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return config, nil
}

func validate(config Config, checkDocker bool) {
	if strings.TrimSpace(config.Image) == "" {
		fatal(errors.New("image is required"))
	}
	if _, err := os.Stat(config.Dockerfile); err != nil {
		fatal(fmt.Errorf("dockerfile: %w", err))
	}
	if checkDocker {
		if _, err := exec.LookPath("docker"); err != nil {
			fatal(errors.New("docker is not installed or is not on PATH"))
		}
	}
	fmt.Println("configuration is valid")
}

func health(config Config) {
	if config.Healthcheck == "" {
		fatal(errors.New("healthcheck is required"))
	}
	status, err := checkHealth(config)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("health check passed: %s\n", status)
}

func checkHealth(config Config) (string, error) {
	timeout := time.Duration(config.Timeout) * time.Second
	client := http.Client{Timeout: timeout}
	response, err := client.Get(config.Healthcheck)
	if err != nil {
		return "", fmt.Errorf("health check failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 400 {
		return "", fmt.Errorf("health check returned %s", response.Status)
	}
	return response.Status, nil
}

func buildArgs(config Config) []string {
	return []string{"build", "-f", config.Dockerfile, "-t", config.Image, config.Context}
}

func rollbackArgs(config Config) []string {
	return []string{"tag", config.PreviousImage, config.Image}
}

func validateRollback(config Config) error {
	if strings.TrimSpace(config.PreviousImage) == "" {
		return errors.New("previous_image is required for rollback")
	}
	if strings.TrimSpace(config.Image) == "" {
		return errors.New("image is required for rollback")
	}
	if strings.TrimSpace(config.PreviousImage) == strings.TrimSpace(config.Image) {
		return errors.New("previous_image must differ from image")
	}
	return nil
}

func run(name string, args ...string) {
	command := exec.Command(name, args...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		fatal(err)
	}
}

func usage() {
	fmt.Println("usage: godeploy [--config path] [--dry-run] validate|build|rollback|health")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "godeploy:", err)
	os.Exit(1)
}
