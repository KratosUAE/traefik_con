// Package parser provides log line parsers for Traefik access log formats (JSON and CLF).
package parser

import (
	"encoding/json"
	"fmt"
	"net"
)

// AccessLog represents a single Traefik access log entry.
// Used by both JSON and CLF parsers for uniform handling.
type AccessLog struct {
	ClientHost       string `json:"ClientHost"`
	ClientAddr       string `json:"ClientAddr"`
	DownstreamStatus int    `json:"DownstreamStatus"`
	OriginStatus     int    `json:"OriginStatus"`
	RequestMethod    string `json:"RequestMethod"`
	RequestPath      string `json:"RequestPath"`
	RouterName       string `json:"RouterName"`
	Duration         int64  `json:"Duration"`
	StartUTC         string `json:"StartUTC"`
	Time             string `json:"time"`
}

// ParseFunc is the signature for log line parsers.
type ParseFunc func([]byte) (*AccessLog, error)

// ParseJSON parses a JSON-formatted Traefik access log line.
func ParseJSON(line []byte) (*AccessLog, error) {
	var log AccessLog
	if err := json.Unmarshal(line, &log); err != nil {
		return nil, fmt.Errorf("parser: invalid JSON: %w", err)
	}
	return &log, nil
}

// ExtractIP returns the client IP from an AccessLog entry.
// Prefers ClientHost; falls back to ClientAddr with port stripped.
func ExtractIP(log *AccessLog) string {
	if log.ClientHost != "" {
		return log.ClientHost
	}

	if log.ClientAddr == "" {
		return ""
	}

	host, _, err := net.SplitHostPort(log.ClientAddr)
	if err != nil {
		// ClientAddr might already be a bare IP.
		return log.ClientAddr
	}
	return host
}

// FormatDuration converts nanoseconds to a human-readable string.
// Examples: "1.23s", "12ms", "450us".
func FormatDuration(ns int64) string {
	const (
		nsPerMicro  = 1_000
		nsPerMilli  = 1_000_000
		nsPerSecond = 1_000_000_000
	)

	switch {
	case ns >= nsPerSecond:
		return fmt.Sprintf("%.2fs", float64(ns)/float64(nsPerSecond))
	case ns >= nsPerMilli:
		return fmt.Sprintf("%dms", ns/nsPerMilli)
	default:
		return fmt.Sprintf("%dus", ns/nsPerMicro)
	}
}
