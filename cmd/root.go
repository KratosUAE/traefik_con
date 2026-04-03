// Package cmd implements the CLI commands for traefik_con.
package cmd

import (
	"bufio"
	"fmt"
	"os"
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

var rootCmd = &cobra.Command{
	Use:   "traefik_con",
	Short: "Traefik monitoring tool",
	Long:  "CLI tool for monitoring Traefik: logs, analytics, certificates, version.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Load IPINFO_TOKEN from ~/.aux/.env.
		loadEnv()

		// Create Docker client.
		ctx := cmd.Context()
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
