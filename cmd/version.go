package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show Traefik version",
	RunE:  runVersion,
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func runVersion(cmd *cobra.Command, args []string) error {
	version, err := dockerClient.GetVersion(cmd.Context())
	if err != nil {
		return fmt.Errorf("failed to get Traefik version: %w", err)
	}

	fmt.Printf("Traefik %s\n", version)
	return nil
}
