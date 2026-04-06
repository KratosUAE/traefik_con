// Package cmd implements the CLI commands for traefik_con.
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"traefik_con/internal/docker"
)

var (
	dockerClient  *docker.Client
	ipinfoToken   string
	containerName string
)

// Version is set at build time or defaults to dev.
var Version = "0.0.1"

var rootCmd = &cobra.Command{
	Use:     "traefik_con",
	Short:   "Traefik monitoring tool",
	Long:    "CLI tool for monitoring Traefik: logs, analytics, certificates, version.",
	Version: Version,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load IPINFO_TOKEN from ~/.aux/.env.
		loadEnv()

		// Set up signal-aware context at root level so all commands
		// get clean cancellation on Ctrl+C.
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
		cmd.SetContext(ctx)
		// stop is deferred in PersistentPostRun via closure.
		_ = stop

		// Create Docker client.
		cli, err := docker.NewClient(ctx)
		if err != nil {
			return fmt.Errorf("failed to connect to Docker: %w", err)
		}
		dockerClient = cli

		// Find Traefik container.
		if err := dockerClient.FindTraefik(ctx, containerName); err != nil {
			dockerClient.Close()
			return err
		}

		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if dockerClient != nil {
			dockerClient.Close()
		}
	},
}

// getDockerClient returns the Docker client or an error if it was not initialized.
// Prevents nil dereference if PersistentPreRunE failed or was skipped.
func getDockerClient() (*docker.Client, error) {
	if dockerClient == nil {
		return nil, fmt.Errorf("docker client not initialized — is Docker running?")
	}
	return dockerClient, nil
}

func init() {
	rootCmd.PersistentFlags().StringVar(&containerName, "container", "", "Container name override (default: auto-detect \"traefik\")")
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

// loadEnv reads key=value pairs from ~/.aux/.env.
// Lines starting with # are skipped. Only IPINFO_TOKEN is extracted.
func loadEnv() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}

	f, err := os.Open(filepath.Join(home, ".aux", ".env"))
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		// Remove surrounding quotes if present.
		value = strings.Trim(value, `"'`)

		if key == "IPINFO_TOKEN" {
			ipinfoToken = value
		}
	}
}
