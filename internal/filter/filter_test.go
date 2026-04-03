package filter

import (
	"testing"
	"time"

	"traefik_con/internal/parser"
)

func TestMatch_NoFilters(t *testing.T) {
	log := &parser.AccessLog{ClientHost: "1.2.3.4", DownstreamStatus: 200}
	opts := Options{}

	if !Match(log, opts) {
		t.Error("expected match with empty options")
	}
}

func TestMatch_IPFilter(t *testing.T) {
	log := &parser.AccessLog{ClientHost: "1.2.3.4", DownstreamStatus: 200}

	if !Match(log, Options{IP: "1.2.3.4"}) {
		t.Error("expected match for matching IP")
	}
	if Match(log, Options{IP: "5.6.7.8"}) {
		t.Error("expected no match for different IP")
	}
}

func TestMatch_StatusFilter(t *testing.T) {
	tests := []struct {
		name   string
		status int
		filter string
		want   bool
	}{
		{"5xx matches 500", 500, "5xx", true},
		{"5xx matches 503", 503, "5xx", true},
		{"5xx no match 200", 200, "5xx", false},
		{"exact 404", 404, "404", true},
		{"exact 404 no match 403", 403, "404", false},
		{"2xx matches 200", 200, "2xx", true},
		{"4xx matches 401", 401, "4xx", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &parser.AccessLog{DownstreamStatus: tt.status}
			got := Match(log, Options{Status: tt.filter})
			if got != tt.want {
				t.Errorf("Match(status=%d, filter=%q) = %v, want %v", tt.status, tt.filter, got, tt.want)
			}
		})
	}
}

func TestMatch_PathFilter(t *testing.T) {
	log := &parser.AccessLog{RequestPath: "/api/v1/users"}

	if !Match(log, Options{Path: "/api"}) {
		t.Error("expected match for path substring")
	}
	if !Match(log, Options{Path: "users"}) {
		t.Error("expected match for path substring 'users'")
	}
	if Match(log, Options{Path: "/admin"}) {
		t.Error("expected no match for non-matching path")
	}
}

func TestMatch_CombinedFilters(t *testing.T) {
	log := &parser.AccessLog{
		ClientHost:       "1.2.3.4",
		DownstreamStatus: 500,
		RequestPath:      "/api/data",
	}

	// All match.
	opts := Options{IP: "1.2.3.4", Status: "5xx", Path: "/api"}
	if !Match(log, opts) {
		t.Error("expected match when all filters match")
	}

	// One fails.
	opts.IP = "9.9.9.9"
	if Match(log, opts) {
		t.Error("expected no match when IP filter fails")
	}
}

func TestMatch_SinceFilter(t *testing.T) {
	now := time.Now().UTC()
	recentTime := now.Add(-30 * time.Minute).Format(time.RFC3339)
	oldTime := now.Add(-2 * time.Hour).Format(time.RFC3339)

	recent := &parser.AccessLog{StartUTC: recentTime}
	old := &parser.AccessLog{StartUTC: oldTime}

	opts := Options{Since: 1 * time.Hour}

	if !Match(recent, opts) {
		t.Error("expected match for recent entry")
	}
	if Match(old, opts) {
		t.Error("expected no match for old entry")
	}
}

func TestIsEmpty(t *testing.T) {
	if !IsEmpty(Options{}) {
		t.Error("expected empty for zero Options")
	}
	if IsEmpty(Options{IP: "1.2.3.4"}) {
		t.Error("expected not empty with IP set")
	}
	if IsEmpty(Options{Since: time.Hour}) {
		t.Error("expected not empty with Since set")
	}
}
