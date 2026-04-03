package docker

import (
	"archive/tar"
	"bytes"
	"testing"
)

func TestExtractFromTar(t *testing.T) {
	// Create a tar archive in memory with a single file.
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	content := []byte("hello from tar")
	hdr := &tar.Header{
		Name: "test.txt",
		Size: int64(len(content)),
		Mode: 0644,
	}

	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("failed to write tar header: %v", err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatalf("failed to write tar content: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("failed to close tar writer: %v", err)
	}

	// Extract.
	got, err := extractFromTar(&buf)
	if err != nil {
		t.Fatalf("extractFromTar failed: %v", err)
	}

	if !bytes.Equal(got, content) {
		t.Errorf("got %q, want %q", got, content)
	}
}

func TestExtractFromTar_EmptyArchive(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	tw.Close()

	_, err := extractFromTar(&buf)
	if err == nil {
		t.Error("expected error for empty tar archive")
	}
}
