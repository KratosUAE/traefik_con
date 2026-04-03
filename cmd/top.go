package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"traefik_con/internal/filter"
	"traefik_con/internal/geo"
	"traefik_con/internal/parser"
)

const defaultTopN = 10

var (
	topN        int
	topSince    string
	topByIP     bool
	topByURL    bool
	topByStatus bool
	topIPStatus string
)

var topCmd = &cobra.Command{
	Use:   "top",
	Short: "Show top access log analytics",
	Long:  "Analyze Traefik access logs: top IPs, URLs, status codes.",
	RunE:  runTop,
}

func init() {
	topCmd.Flags().IntVarP(&topN, "lines", "n", defaultTopN, "Number of top entries to show")
	topCmd.Flags().StringVar(&topSince, "since", "", "Only entries within duration (e.g. 1h, 30m)")
	topCmd.Flags().BoolVar(&topByIP, "ip", false, "Top by client IP")
	topCmd.Flags().BoolVar(&topByURL, "url", false, "Top by URL path")
	topCmd.Flags().BoolVar(&topByStatus, "status", false, "Top by status code")
	topCmd.Flags().StringVar(&topIPStatus, "ip-status", "", "Top IPs for specific status code (e.g. 404)")

	rootCmd.AddCommand(topCmd)
}

type countEntry struct {
	Key   string
	Count int
}

func runTop(cmd *cobra.Command, args []string) error {
	// Use local mode flags so we don't mutate the package-level cobra flag variables.
	modeByIP := topByIP
	modeByURL := topByURL
	modeByStatus := topByStatus
	modeIPStatus := topIPStatus

	// Default to --ip if no mode specified.
	if !modeByIP && !modeByURL && !modeByStatus && modeIPStatus == "" {
		modeByIP = true
	}

	// Parse --since duration.
	var sinceDur time.Duration
	if topSince != "" {
		var err error
		sinceDur, err = time.ParseDuration(topSince)
		if err != nil {
			return fmt.Errorf("invalid --since value: %w", err)
		}
	}

	// Stream access log to avoid loading the entire file into memory.
	reader, err := dockerClient.CopyFileStream(cmd.Context(), accessLogPath)
	if err != nil {
		return fmt.Errorf("failed to read access log: %w", err)
	}
	defer reader.Close()

	opts := filter.Options{Since: sinceDur}

	// Aggregate counts via streaming scanner — only the counts map is kept.
	counts := make(map[string]int)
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

		entry, err := parse(b)
		if err != nil {
			continue
		}

		if sinceDur > 0 && !filter.Match(entry, opts) {
			continue
		}

		key := aggregationKeyLocal(entry, modeByIP, modeByURL, modeByStatus, modeIPStatus)
		if key != "" {
			counts[key]++
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading access log: %w", err)
	}

	if len(counts) == 0 {
		fmt.Println("No log entries found.")
		return nil
	}

	// Sort by count descending.
	sorted := sortCounts(counts)
	if len(sorted) > topN {
		sorted = sorted[:topN]
	}

	// Geo enrichment for IP-based modes.
	var geoCache *geo.Cache
	if (modeByIP || modeIPStatus != "") && ipinfoToken != "" {
		home, _ := os.UserHomeDir()
		cachePath := filepath.Join(home, ".cache", "traefik-con", "geo.json")
		geoCache, err = geo.NewCache(cachePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to load geo cache: %v\n", err)
		} else {
			ips := make([]string, 0, len(sorted))
			for _, e := range sorted {
				ip := e.Key
				// For ip-status mode, key is "ip:status" -- extract IP using LastIndex
				// to correctly handle IPv6 addresses that contain colons.
				if modeIPStatus != "" {
					if idx := strings.LastIndex(ip, ":"); idx >= 0 {
						ip = ip[:idx]
					}
				}
				ips = append(ips, ip)
			}

			if err := geo.Lookup(cmd.Context(), geoCache, ips, ipinfoToken); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: geo lookup failed: %v\n", err)
			}
		}
	} else if (modeByIP || modeIPStatus != "") && ipinfoToken == "" {
		fmt.Fprintf(os.Stderr, "Warning: IPINFO_TOKEN not set, skipping geo enrichment\n")
	}

	// Print results.
	printTopTable(sorted, geoCache, modeIPStatus)

	return nil
}

// aggregationKeyLocal returns the map key for the given mode flags (local variables,
// not the package-level cobra flags).
func aggregationKeyLocal(entry *parser.AccessLog, byIP, byURL, byStatus bool, ipStatus string) string {
	switch {
	case byIP:
		return parser.ExtractIP(entry)
	case byURL:
		return entry.RequestPath
	case byStatus:
		return fmt.Sprintf("%d", entry.DownstreamStatus)
	case ipStatus != "":
		status := fmt.Sprintf("%d", entry.DownstreamStatus)
		if status == ipStatus || (len(ipStatus) == 3 && ipStatus[1:] == "xx" && status[0] == ipStatus[0]) {
			return fmt.Sprintf("%s:%s", parser.ExtractIP(entry), status)
		}
		return ""
	default:
		return parser.ExtractIP(entry)
	}
}

func sortCounts(counts map[string]int) []countEntry {
	entries := make([]countEntry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, countEntry{Key: k, Count: v})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})

	return entries
}

func printTopTable(entries []countEntry, geoCache *geo.Cache, ipStatus string) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	if geoCache != nil {
		fmt.Fprintf(w, "#\tKEY\tCOUNT\tLOCATION\n")
	} else {
		fmt.Fprintf(w, "#\tKEY\tCOUNT\n")
	}

	for i, e := range entries {
		if geoCache != nil {
			ip := e.Key
			// Extract IP from "ip:status" key using LastIndex to handle IPv6.
			if idx := strings.LastIndex(ip, ":"); ipStatus != "" && idx >= 0 {
				ip = ip[:idx]
			}

			location := ""
			if entry, ok := geoCache.Get(ip); ok {
				location = fmt.Sprintf("%s, %s (%s)", entry.City, entry.Country, entry.Org)
			}
			fmt.Fprintf(w, "%d\t%s\t%d\t%s\n", i+1, e.Key, e.Count, location)
		} else {
			fmt.Fprintf(w, "%d\t%s\t%d\n", i+1, e.Key, e.Count)
		}
	}

	w.Flush()
}
