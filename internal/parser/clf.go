package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// clfRegex matches Traefik CLF access log lines.
// Uses [^"]* instead of .* inside quotes to avoid greedy over-matching
// with Traefik's extended fields (router, service URL, duration).
// Groups: [1]=IP, [2]=timestamp, [3]=method, [4]=path, [5]=status, [6]=duration (optional).
var clfRegex = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "(\w+) (\S+) [^"]*" (\d+)`)

// durationSuffix extracts the trailing duration from Traefik CLF lines (e.g. "1ms", "250us", "2s").
var durationRegex = regexp.MustCompile(`(\d+)(ms|us|s)\s*$`)

// ParseCLF parses a CLF-formatted Traefik access log line.
func ParseCLF(line []byte) (*AccessLog, error) {
	matches := clfRegex.FindSubmatch(line)
	if matches == nil {
		return nil, fmt.Errorf("parser: line does not match CLF format")
	}

	status, err := strconv.Atoi(string(matches[5]))
	if err != nil {
		return nil, fmt.Errorf("parser: invalid status code: %w", err)
	}

	log := &AccessLog{
		ClientHost:       string(matches[1]),
		RequestMethod:    string(matches[3]),
		RequestPath:      string(matches[4]),
		DownstreamStatus: status,
	}

	// Parse timestamp for --since filtering.
	if ts := string(matches[2]); ts != "" {
		if t, err := time.Parse("02/Jan/2006:15:04:05 -0700", ts); err == nil {
			log.StartUTC = t.UTC().Format(time.RFC3339Nano)
		}
	}

	// Parse trailing duration (Traefik extension: "1ms", "250us", "2s").
	if dm := durationRegex.FindSubmatch(line); dm != nil {
		val, _ := strconv.ParseInt(string(dm[1]), 10, 64)
		switch string(dm[2]) {
		case "s":
			log.Duration = val * 1_000_000_000
		case "ms":
			log.Duration = val * 1_000_000
		case "us":
			log.Duration = val * 1_000
		}
	}

	// Extract router name from Traefik extended CLF (e.g. "site@docker").
	if idx := strings.LastIndex(string(line), "\" \""); idx >= 0 {
		rest := string(line[idx+3:])
		if end := strings.Index(rest, "\""); end >= 0 {
			log.RouterName = rest[:end]
		}
	}

	return log, nil
}
