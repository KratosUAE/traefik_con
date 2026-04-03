package parser

import (
	"testing"
)

func TestParseCLF_Valid(t *testing.T) {
	line := []byte(`192.168.1.1 - frank [10/Oct/2000:13:55:36 -0700] "GET /apache_pb.gif HTTP/1.0" 200 2326`)

	log, err := ParseCLF(line)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if log.ClientHost != "192.168.1.1" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "192.168.1.1")
	}
	if log.RequestMethod != "GET" {
		t.Errorf("RequestMethod = %q, want %q", log.RequestMethod, "GET")
	}
	if log.RequestPath != "/apache_pb.gif" {
		t.Errorf("RequestPath = %q, want %q", log.RequestPath, "/apache_pb.gif")
	}
	if log.DownstreamStatus != 200 {
		t.Errorf("DownstreamStatus = %d, want %d", log.DownstreamStatus, 200)
	}
}

func TestParseCLF_Invalid(t *testing.T) {
	_, err := ParseCLF([]byte("totally not a log line"))
	if err == nil {
		t.Fatal("expected error for invalid CLF line")
	}
}

func TestParseCLF_POST(t *testing.T) {
	line := []byte(`10.0.0.1 - - [01/Jan/2026:12:00:00 +0000] "POST /api/data HTTP/1.1" 404 512`)

	log, err := ParseCLF(line)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if log.RequestMethod != "POST" {
		t.Errorf("RequestMethod = %q, want %q", log.RequestMethod, "POST")
	}
	if log.DownstreamStatus != 404 {
		t.Errorf("DownstreamStatus = %d, want %d", log.DownstreamStatus, 404)
	}
}

func TestParseCLF_TraefikExtended(t *testing.T) {
	line := []byte(`20.46.151.106 - - [05/Mar/2026:11:47:17 +0000] "HEAD / HTTP/2.0" 200 0 "-" "-" 1 "site@docker" "http://172.18.0.2:80" 1ms`)

	log, err := ParseCLF(line)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if log.ClientHost != "20.46.151.106" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "20.46.151.106")
	}
	if log.RequestMethod != "HEAD" {
		t.Errorf("RequestMethod = %q, want %q", log.RequestMethod, "HEAD")
	}
	if log.RequestPath != "/" {
		t.Errorf("RequestPath = %q, want %q", log.RequestPath, "/")
	}
	if log.DownstreamStatus != 200 {
		t.Errorf("DownstreamStatus = %d, want %d", log.DownstreamStatus, 200)
	}
	if log.Duration != 1_000_000 {
		t.Errorf("Duration = %d, want %d (1ms)", log.Duration, 1_000_000)
	}
	if log.StartUTC == "" {
		t.Error("StartUTC should be set from CLF timestamp")
	}
}

func TestParseCLF_TraefikDurationVariants(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantDur  int64
		wantStat int
	}{
		{
			"milliseconds",
			`1.2.3.4 - - [01/Jan/2026:00:00:00 +0000] "GET / HTTP/1.1" 301 0 "-" "-" 1 "r@d" "http://x" 250ms`,
			250_000_000,
			301,
		},
		{
			"seconds",
			`1.2.3.4 - - [01/Jan/2026:00:00:00 +0000] "GET /slow HTTP/1.1" 504 0 "-" "-" 1 "r@d" "http://x" 5s`,
			5_000_000_000,
			504,
		},
		{
			"microseconds",
			`1.2.3.4 - - [01/Jan/2026:00:00:00 +0000] "GET /fast HTTP/1.1" 200 100 "-" "-" 1 "r@d" "http://x" 100us`,
			100_000,
			200,
		},
		{
			"no duration (plain CLF)",
			`1.2.3.4 - - [01/Jan/2026:00:00:00 +0000] "GET / HTTP/1.1" 404 0`,
			0,
			404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := ParseCLF([]byte(tt.line))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if log.DownstreamStatus != tt.wantStat {
				t.Errorf("DownstreamStatus = %d, want %d", log.DownstreamStatus, tt.wantStat)
			}
			if log.Duration != tt.wantDur {
				t.Errorf("Duration = %d, want %d", log.Duration, tt.wantDur)
			}
		})
	}
}
