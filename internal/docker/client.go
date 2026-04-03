// Package docker provides a Docker SDK client for interacting with a Traefik container.
package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	dockerclient "github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

// Client wraps the Docker SDK client and holds the resolved Traefik container ID.
type Client struct {
	cli         *dockerclient.Client
	containerID string
	composeDir  string
}

// NewClient creates a Docker SDK client using environment defaults with API version negotiation.
func NewClient(ctx context.Context) (*Client, error) {
	cli, err := dockerclient.NewClientWithOpts(
		dockerclient.FromEnv,
		dockerclient.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return nil, fmt.Errorf("docker: failed to create client: %w", err)
	}

	// Verify connectivity.
	_, err = cli.Ping(ctx)
	if err != nil {
		cli.Close()
		return nil, fmt.Errorf("docker: failed to ping daemon: %w", err)
	}

	return &Client{cli: cli}, nil
}

// FindTraefik locates the running Traefik container by name filter.
// It stores the container ID and compose working directory for later use.
func (c *Client) FindTraefik(ctx context.Context, name string) error {
	if name == "" {
		name = "traefik"
	}

	args := filters.NewArgs(filters.Arg("name", name))
	containers, err := c.cli.ContainerList(ctx, container.ListOptions{Filters: args})
	if err != nil {
		return fmt.Errorf("docker: failed to list containers: %w", err)
	}

	if len(containers) == 0 {
		return fmt.Errorf("docker: no running container matching %q found", name)
	}

	c.containerID = containers[0].ID

	// Extract compose working directory from labels.
	if dir, ok := containers[0].Labels["com.docker.compose.project.working_dir"]; ok {
		c.composeDir = dir
	}

	return nil
}

// ComposeDir returns the docker-compose project working directory.
func (c *Client) ComposeDir() string {
	return c.composeDir
}

// ContainerID returns the resolved Traefik container ID.
func (c *Client) ContainerID() string {
	return c.containerID
}

// CopyFile reads a file from the container using CopyFromContainer.
// The caller receives the raw file bytes. Internally handles tar extraction.
func (c *Client) CopyFile(ctx context.Context, path string) ([]byte, error) {
	rc, _, err := c.cli.CopyFromContainer(ctx, c.containerID, path)
	if err != nil {
		return nil, fmt.Errorf("docker: failed to copy %s: %w", path, err)
	}
	defer rc.Close()

	return extractFromTar(rc)
}

// CopyFileStream reads a file from the container and returns a streaming reader.
// The caller must close the returned ReadCloser. Handles tar extraction without
// buffering the entire file in memory.
func (c *Client) CopyFileStream(ctx context.Context, path string) (io.ReadCloser, error) {
	rc, _, err := c.cli.CopyFromContainer(ctx, c.containerID, path)
	if err != nil {
		return nil, fmt.Errorf("docker: failed to copy %s: %w", path, err)
	}

	pr, pw := io.Pipe()

	go func() {
		tr := tar.NewReader(rc)
		if _, err := tr.Next(); err != nil {
			rc.Close()
			pw.CloseWithError(fmt.Errorf("docker: failed to read tar entry: %w", err))
			return
		}
		_, copyErr := io.Copy(pw, tr)
		rc.Close()
		pw.CloseWithError(copyErr)
	}()

	return pr, nil
}

// FindAcmePath inspects container mounts to locate the acme.json path inside the container.
// First checks for a direct acme.json file mount, then looks for common Let's Encrypt
// directory mounts (letsencrypt, acme, ssl, certs). Falls back to /etc/traefik/acme.json.
func (c *Client) FindAcmePath(ctx context.Context) (string, error) {
	inspect, err := c.cli.ContainerInspect(ctx, c.containerID)
	if err != nil {
		return "", fmt.Errorf("docker: failed to inspect container: %w", err)
	}

	// Check for direct acme.json file mount.
	for _, m := range inspect.Mounts {
		if strings.HasSuffix(m.Destination, "acme.json") {
			return m.Destination, nil
		}
	}

	// Check for common Let's Encrypt directory mounts.
	leDirs := []string{"letsencrypt", "acme", "ssl", "certs", "certificates"}
	for _, m := range inspect.Mounts {
		base := strings.ToLower(filepath.Base(m.Destination))
		for _, d := range leDirs {
			if base == d {
				return filepath.Join(m.Destination, "acme.json"), nil
			}
		}
	}

	// Default fallback path used in common Traefik deployments.
	return "/etc/traefik/acme.json", nil
}

// extractFromTar reads the first file from a tar archive stream and returns its contents.
func extractFromTar(rc io.Reader) ([]byte, error) {
	tr := tar.NewReader(rc)

	_, err := tr.Next()
	if err != nil {
		return nil, fmt.Errorf("docker: failed to read tar entry: %w", err)
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, tr); err != nil {
		return nil, fmt.Errorf("docker: failed to read file from tar: %w", err)
	}

	return buf.Bytes(), nil
}

// execReadCloser wraps a pipe reader produced by demultiplexing a HijackedResponse.
// The goroutine drains the exec stream via stdcopy.StdCopy and closes pw when done.
type execReadCloser struct {
	pr   *io.PipeReader
	resp types.HijackedResponse
}

func (e *execReadCloser) Read(p []byte) (int, error) {
	return e.pr.Read(p)
}

func (e *execReadCloser) Close() error {
	e.resp.Close()
	return e.pr.Close()
}

// ExecStream creates an exec instance in the container and returns a reader for its output.
// Used for streaming commands like "tail -f". The Docker exec multiplexed stream
// (8-byte frame headers) is demultiplexed with stdcopy.StdCopy so the caller
// receives clean stdout bytes.
func (c *Client) ExecStream(ctx context.Context, cmd []string) (io.ReadCloser, error) {
	execCfg := container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	}

	execID, err := c.cli.ContainerExecCreate(ctx, c.containerID, execCfg)
	if err != nil {
		return nil, fmt.Errorf("docker: failed to create exec: %w", err)
	}

	resp, err := c.cli.ContainerExecAttach(ctx, execID.ID, container.ExecAttachOptions{})
	if err != nil {
		return nil, fmt.Errorf("docker: failed to attach exec: %w", err)
	}

	pr, pw := io.Pipe()

	go func() {
		// stdcopy.StdCopy demultiplexes the Docker multiplexed stream into stdout/stderr.
		_, copyErr := stdcopy.StdCopy(pw, io.Discard, resp.Reader)
		resp.Close()
		pw.CloseWithError(copyErr)
	}()

	return &execReadCloser{pr: pr, resp: resp}, nil
}

// GetVersion returns the Traefik version from the container image tag.
// Falls back to exec "traefik version" if image tag is unavailable.
func (c *Client) GetVersion(ctx context.Context) (string, error) {
	inspect, err := c.cli.ContainerInspect(ctx, c.containerID)
	if err != nil {
		return "", fmt.Errorf("docker: failed to inspect container: %w", err)
	}

	// Try image tag first (e.g., "traefik:v3.0").
	image := inspect.Config.Image
	if parts := strings.SplitN(image, ":", 2); len(parts) == 2 && parts[1] != "latest" {
		return parts[1], nil
	}

	// Fallback: exec traefik version inside container.
	execCfg := container.ExecOptions{
		Cmd:          []string{"traefik", "version"},
		AttachStdout: true,
	}

	execID, err := c.cli.ContainerExecCreate(ctx, c.containerID, execCfg)
	if err != nil {
		return "", fmt.Errorf("docker: failed to create version exec: %w", err)
	}

	resp, err := c.cli.ContainerExecAttach(ctx, execID.ID, container.ExecAttachOptions{})
	if err != nil {
		return "", fmt.Errorf("docker: failed to attach version exec: %w", err)
	}
	defer resp.Close()

	// Use stdcopy.StdCopy to demultiplex the Docker multiplexed stream.
	var stdout bytes.Buffer
	if _, err := stdcopy.StdCopy(&stdout, io.Discard, resp.Reader); err != nil {
		return "", fmt.Errorf("docker: failed to read version output: %w", err)
	}

	return strings.TrimSpace(stdout.String()), nil
}

// Close closes the underlying Docker client.
func (c *Client) Close() error {
	if c.cli != nil {
		return c.cli.Close()
	}
	return nil
}
