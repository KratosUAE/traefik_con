package parser

import (
	"testing"
)

func TestDetectAndParse_JSON(t *testing.T) {
	line := []byte(`{"ClientHost":"1.2.3.4","DownstreamStatus":200,"RequestMethod":"GET","RequestPath":"/"}`)

	log, err := DetectAndParse(line)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if log.ClientHost != "1.2.3.4" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "1.2.3.4")
	}
}

func TestDetectAndParse_CLF(t *testing.T) {
	line := []byte(`10.0.0.1 - - [01/Jan/2026:00:00:00 +0000] "GET /test HTTP/1.1" 301 0`)

	log, err := DetectAndParse(line)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if log.ClientHost != "10.0.0.1" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "10.0.0.1")
	}
	if log.DownstreamStatus != 301 {
		t.Errorf("DownstreamStatus = %d, want %d", log.DownstreamStatus, 301)
	}
}

func TestDetectAndParse_Invalid(t *testing.T) {
	_, err := DetectAndParse([]byte("garbage"))
	if err == nil {
		t.Fatal("expected error for garbage input")
	}
}

func TestNewParser_JSON(t *testing.T) {
	firstLine := []byte(`{"ClientHost":"1.2.3.4","DownstreamStatus":200,"RequestMethod":"GET","RequestPath":"/"}`)
	parse := NewParser(firstLine)

	// Should return ParseJSON.
	log, err := parse(firstLine)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.ClientHost != "1.2.3.4" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "1.2.3.4")
	}
}

func TestNewParser_CLF(t *testing.T) {
	firstLine := []byte(`10.0.0.1 - - [01/Jan/2026:00:00:00 +0000] "GET /test HTTP/1.1" 200 0`)
	parse := NewParser(firstLine)

	log, err := parse(firstLine)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.ClientHost != "10.0.0.1" {
		t.Errorf("ClientHost = %q, want %q", log.ClientHost, "10.0.0.1")
	}
}
