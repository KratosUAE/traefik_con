package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"traefik_con/internal/certs"
)

var (
	certsAcmePath string
)

var certsCmd = &cobra.Command{
	Use:   "certs",
	Short: "Show SSL certificate information",
	Long:  "Parse acme.json and display certificate expiry dates with color coding.",
	RunE:  runCerts,
}

func init() {
	certsCmd.Flags().StringVar(&certsAcmePath, "acme-path", "", "Override acme.json path inside the container")
	rootCmd.AddCommand(certsCmd)
}

func runCerts(cmd *cobra.Command, args []string) error {
	acmePath := certsAcmePath
	if acmePath == "" {
		// Inspect container mounts to find the acme.json container-internal path.
		var err error
		acmePath, err = dockerClient.FindAcmePath(cmd.Context())
		if err != nil {
			return fmt.Errorf("failed to determine acme.json path: %w", err)
		}
	}

	data, err := dockerClient.CopyFile(cmd.Context(), acmePath)
	if err != nil {
		return fmt.Errorf("failed to read acme.json from %s: %w", acmePath, err)
	}

	certInfos, err := certs.ParseAcmeJSON(data)
	if err != nil {
		return fmt.Errorf("failed to parse certificates: %w", err)
	}

	if len(certInfos) == 0 {
		fmt.Println("No certificates found in acme.json.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "DOMAIN\tISSUER\tNOT BEFORE\tNOT AFTER\tDAYS LEFT\n")

	for _, ci := range certInfos {
		color := certs.ColorForDays(ci.DaysLeft)
		reset := certs.ColorReset()

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s%d%s\n",
			ci.Domain,
			ci.Issuer,
			ci.NotBefore.Format("2006-01-02"),
			ci.NotAfter.Format("2006-01-02"),
			color, ci.DaysLeft, reset,
		)
	}

	w.Flush()
	return nil
}
