package docker

import (
	"context"
	"fmt"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"io"
	"os"
	"log"
	"bufio"

    "github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/username/honeypot-aas/internal/messaging"
)

type Client struct {
	api *client.Client
}

func NewClient() (*Client, error) {
	apiClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &Client{api: apiClient}, nil
}

// DeployHoneypot pulls the image and starts a container
func (c *Client) DeployHoneypot(ctx context.Context, imageName string, hostPort string, containerPort string) (string, error) {
	fmt.Printf("Pulling image %s...\n", imageName)
	reader, err := c.api.ImagePull(ctx, imageName, image.PullOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to pull image: %w", err)
	}
	io.Copy(os.Stdout, reader)
	reader.Close()

	hostBinding := nat.PortBinding{
		HostIP:   "0.0.0.0",
		HostPort: hostPort,
	}
	containerPortNat := nat.Port(containerPort + "/tcp")
	
	portMap := nat.PortMap{
		containerPortNat: []nat.PortBinding{hostBinding},
	}

	resp, err := c.api.ContainerCreate(ctx, &container.Config{
		Image: imageName,
		Tty:   false,
		ExposedPorts: nat.PortSet{
			containerPortNat: struct{}{},
		},
		Labels: map[string]string{
			"hdaas.honeypot": "true",
		},
	}, &container.HostConfig{
		PortBindings: portMap,
	}, nil, nil, "")
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	if err := c.api.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return "", fmt.Errorf("failed to start container: %w", err)
	}

	return resp.ID, nil
}

func (c *Client) ListContainers(ctx context.Context) ([]types.Container, error) {
	f := filters.NewArgs()
	f.Add("label", "hdaas.honeypot=true")

	containers, err := c.api.ContainerList(ctx, container.ListOptions{Filters: f})
	if err != nil {
		return nil, err
	}
	return containers, nil
}

// RemoveHoneypot stops and removes a container by its ID
func (c *Client) RemoveHoneypot(ctx context.Context, containerID string) error {
	// Stop container first
	timeout := 5 // seconds
	if err := c.api.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout}); err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	// Remove container
	if err := c.api.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true}); err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}

	return nil
}

// StreamContainerLogs tails the container logs and publishes them to NATS
func (c *Client) StreamContainerLogs(ctx context.Context, containerID string, eventType string, msgClient *messaging.NATSClient) {
	log.Printf("Starting log streaming for container %s", containerID)
	
	reader, err := c.api.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Tail:       "0", // only new logs
	})
	if err != nil {
		log.Printf("Failed to get container logs: %v", err)
		return
	}
	defer reader.Close()

	// Create a pipe so we can scan line by line after stdcopy demultiplexes it
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		// Docker multiplexes stdout and stderr. stdcopy demultiplexes them to pw.
		stdcopy.StdCopy(pw, pw, reader)
	}()

	importBufio := bufio.NewScanner(pr)
	for importBufio.Scan() {
		line := importBufio.Text()
		msgClient.PublishAlert(eventType, containerID, line)
		log.Printf("[Honeypot %s]: %s", containerID[:8], line)
	}

	log.Printf("Log streaming ended for %s", containerID)
}
