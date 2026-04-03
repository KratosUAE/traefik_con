package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"traefik_con/internal/ansi"
	"traefik_con/internal/filter"
	"traefik_con/internal/parser"
)

const (
	defaultLogLines = 50
	accessLogPath   = "/var/log/traefik/access.log"
)

var (
	logN      int
	logIP     string
	logStatus string
	logPath   string
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "View Traefik access logs",
	Long:  "View Traefik access logs with filtering. Use -n 0 for follow mode.",
	RunE:  runLog,
}

func init() {
	logCmd.Flags().IntVarP(&logN, "lines", "n", defaultLogLines, "Number of lines (0 = follow mode)")
	logCmd.Flags().StringVar(&logIP, "ip", "", "Filter by client IP")
	logCmd.Flags().StringVar(&logStatus, "status", "", "Filter by status (e.g. 5xx, 404)")
	logCmd.Flags().StringVar(&logPath, "path", "", "Filter by request path substring")

	rootCmd.AddCommand(logCmd)
}

func runLog(cmd *cobra.Command, args []string) error {
	opts := filter.Options{
		IP:     logIP,
		Status: logStatus,
		Path:   logPath,
	}

	if logN == 0 {
		return followLog(cmd, opts)
	}

	return tailLog(cmd, opts)
}

// tailLog streams the access log from the container and displays the last N lines
// using a ring buffer — avoiding loading the entire file into memory.
func tailLog(cmd *cobra.Command, opts filter.Options) error {
	reader, err := dockerClient.CopyFileStream(cmd.Context(), accessLogPath)
	if err != nil {
		return fmt.Errorf("failed to read access log: %w", err)
	}
	defer reader.Close()

	// Ring buffer to hold the last logN lines.
	ring := make([][]byte, logN)
	pos := 0
	total := 0

	var parse parser.ParseFunc
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		b := scanner.Bytes()
		if len(b) == 0 {
			continue
		}

		// Detect format from the very first non-empty line.
		if parse == nil {
			parse = parser.NewParser(b)
		}

		// Copy bytes into the ring buffer (scanner reuses its internal buffer).
		line := make([]byte, len(b))
		copy(line, b)
		ring[pos%logN] = line
		pos++
		total++
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading access log: %w", err)
	}

	if total == 0 {
		fmt.Println("No log entries found.")
		return nil
	}

	// Reconstruct ordered slice from the ring buffer.
	var lines [][]byte
	if total <= logN {
		lines = ring[:total]
	} else {
		start := pos % logN
		lines = make([][]byte, logN)
		for i := 0; i < logN; i++ {
			lines[i] = ring[(start+i)%logN]
		}
	}

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		entry, err := parse(line)
		if err != nil {
			continue
		}

		if !filter.IsEmpty(opts) && !filter.Match(entry, opts) {
			continue
		}

		printLogEntry(entry)
	}

	return nil
}

// followLog streams the access log in real-time using tail -f.
func followLog(cmd *cobra.Command, opts filter.Options) error {
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()

	reader, err := dockerClient.ExecStream(ctx, []string{"tail", "-f", accessLogPath})
	if err != nil {
		return fmt.Errorf("failed to start log stream: %w", err)
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)

	var parse parser.ParseFunc
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		// Detect format from first line.
		if parse == nil {
			parse = parser.NewParser(line)
		}

		entry, err := parse(line)
		if err != nil {
			continue
		}

		if !filter.IsEmpty(opts) && !filter.Match(entry, opts) {
			continue
		}

		printLogEntry(entry)
	}

	return nil
}

// printLogEntry prints a formatted access log entry with colored status.
func printLogEntry(entry *parser.AccessLog) {
	ip := parser.ExtractIP(entry)
	status := entry.DownstreamStatus
	dur := parser.FormatDuration(entry.Duration)

	color := statusColor(status)

	fmt.Fprintf(os.Stdout, "%s%-15s%s %s%d%s %s%-7s%s %s %s\n",
		ansi.Cyan, ip, ansi.Reset,
		color, status, ansi.Reset,
		ansi.Reset, entry.RequestMethod, ansi.Reset,
		entry.RequestPath,
		dur,
	)
}

// statusColor returns the ANSI color for a given HTTP status code.
// Uses integer arithmetic (code/100) instead of string conversion.
func statusColor(code int) string {
	switch code / 100 {
	case 2:
		return ansi.Green
	case 4:
		return ansi.Yellow
	case 5:
		return ansi.Red
	default:
		return ansi.Reset
	}
}
