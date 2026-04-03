// Package filter provides AND-combined log entry filtering.
package filter

import (
	"strconv"
	"strings"
	"time"

	"traefik_con/internal/parser"
)

// Options configures log filtering. All non-zero fields are AND-combined.
type Options struct {
	IP     string        // Exact IP match.
	Status string        // "5xx"/"4xx"/"2xx" pattern or exact "404", "502".
	Path   string        // Substring match in RequestPath.
	Since  time.Duration // Only entries newer than now-since.
}

// IsEmpty returns true if no filters are set.
func IsEmpty(opts Options) bool {
	return opts.IP == "" && opts.Status == "" && opts.Path == "" && opts.Since == 0
}

// Match returns true if the log entry matches all non-empty filters.
func Match(log *parser.AccessLog, opts Options) bool {
	if opts.IP != "" {
		if parser.ExtractIP(log) != opts.IP {
			return false
		}
	}

	if opts.Status != "" {
		if !matchStatus(log.DownstreamStatus, opts.Status) {
			return false
		}
	}

	if opts.Path != "" {
		if !strings.Contains(log.RequestPath, opts.Path) {
			return false
		}
	}

	if opts.Since > 0 {
		if !matchSince(log, opts.Since) {
			return false
		}
	}

	return true
}

// matchStatus checks if a status code matches the filter pattern.
// "5xx" matches 500-599, "404" matches only 404.
func matchStatus(code int, pattern string) bool {
	if strings.HasSuffix(pattern, "xx") {
		// Class match: compare first digit.
		return len(pattern) >= 1 && strconv.Itoa(code)[0] == pattern[0]
	}

	// Exact match.
	expected, err := strconv.Atoi(pattern)
	if err != nil {
		return false
	}
	return code == expected
}

// matchSince checks if the log entry timestamp is within the since duration.
func matchSince(log *parser.AccessLog, since time.Duration) bool {
	cutoff := time.Now().Add(-since)

	// Try StartUTC first (RFC3339 from Traefik).
	if log.StartUTC != "" {
		if t, err := time.Parse(time.RFC3339, log.StartUTC); err == nil {
			return t.After(cutoff)
		}
		// Traefik also uses this format.
		if t, err := time.Parse("2006-01-02T15:04:05.999999999Z", log.StartUTC); err == nil {
			return t.After(cutoff)
		}
	}

	// Try Time field.
	if log.Time != "" {
		if t, err := time.Parse(time.RFC3339, log.Time); err == nil {
			return t.After(cutoff)
		}
	}

	// Cannot determine time -- include entry.
	return true
}
