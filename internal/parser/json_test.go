package parser

import (
	"testing"
)

func TestParseJSON_Valid(t *testing.T) {
	line := []byte(`{"ClientHost":"1.2.3.4","ClientAddr":"1.2.3.4:54321","DownstreamStatus":200,"OriginStatus":200,"RequestMethod":"GET","RequestPath":"/api/v1","RouterName":"web@docker","Duration":123456789,"StartUTC":"2026-01-01T00:00:00Z","time":"2026-01-01T00:00:00Z"}`)

	log, err := ParseJSON(line)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if log.ClientHost != "1.2.3.4" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "1.2.3.4")
	}
	if log.DownstreamStatus != 200 {
		t.Errorf("DownstreamStatus = %d, want %d", log.DownstreamStatus, 200)
	}
	if log.RequestMethod != "GET" {
		t.Errorf("RequestMethod = %q, want %q", log.RequestMethod, "GET")
	}
	if log.RequestPath != "/api/v1" {
		t.Errorf("RequestPath = %q, want %q", log.RequestPath, "/api/v1")
	}
	if log.Duration != 123456789 {
		t.Errorf("Duration = %d, want %d", log.Duration, 123456789)
	}
}

func TestParseJSON_Invalid(t *testing.T) {
	_, err := ParseJSON([]byte("not json"))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestExtractIP(t *testing.T) {
	tests := []struct {
		name string
		log  *AccessLog
		want string
	}{
		{"client host set", &AccessLog{ClientHost: "1.2.3.4"}, "1.2.3.4"},
		{"fallback to client addr", &AccessLog{ClientAddr: "5.6.7.8:443"}, "5.6.7.8"},
		{"bare IP in client addr", &AccessLog{ClientAddr: "9.10.11.12"}, "9.10.11.12"},
		{"both set prefers host", &AccessLog{ClientHost: "1.1.1.1", ClientAddr: "2.2.2.2:80"}, "1.1.1.1"},
		{"empty", &AccessLog{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractIP(tt.log)
			if got != tt.want {
				t.Errorf("ExtractIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name string
		ns   int64
		want string
	}{
		{"seconds", 2_500_000_000, "2.50s"},
		{"milliseconds", 12_000_000, "12ms"},
		{"microseconds", 450_000, "450us"},
		{"zero", 0, "0us"},
		{"one second", 1_000_000_000, "1.00s"},
		{"sub-millisecond", 999_999, "999us"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatDuration(tt.ns)
			if got != tt.want {
				t.Errorf("FormatDuration(%d) = %q, want %q", tt.ns, got, tt.want)
			}
		})
	}
}
