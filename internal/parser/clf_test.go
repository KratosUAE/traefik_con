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
