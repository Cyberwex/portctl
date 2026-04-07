// Package docker talks to the Docker daemon over its unix socket.
// Uses stdlib net/http — no 50MB Docker SDK dependency.
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
)

const (
	defaultSocket  = "/var/run/docker.sock"
	apiVersion     = "v1.41"
	requestTimeout = 5 * time.Second
)

// ContainerInfo is what we care about from the Docker API response.
type ContainerInfo struct {
	Labels  map[string]string `json:"Labels"`
	ID      string            `json:"Id"`
	Image   string            `json:"Image"`
	State   string            `json:"State"`
	Status  string            `json:"Status"`
	Ports   []ContainerPort   `json:"Ports"`
	Names   []string          `json:"Names"`
	Created int64             `json:"Created"`
}

// ContainerPort is one port mapping from the Docker API.
type ContainerPort struct {
	IP          string `json:"IP"`
	Type        string `json:"Type"`
	PrivatePort uint16 `json:"PrivatePort"`
	PublicPort  uint16 `json:"PublicPort"`
}

// ShortName strips the leading "/" that Docker adds to container names.
func (c *ContainerInfo) ShortName() string {
	if len(c.Names) == 0 {
		return c.ID[:12]
	}
	name := c.Names[0]
	if name != "" && name[0] == '/' {
		return name[1:]
	}
	return name
}

// Client discovers running Docker containers and their port mappings.
type Client interface {
	ListContainers(ctx context.Context) ([]ContainerInfo, error)
	IsAvailable(ctx context.Context) bool
}

type httpClient struct {
	client *http.Client
	host   string
}

// NewClient connects to the Docker daemon via the default unix socket.
func NewClient() (Client, error) {
	return NewClientWithSocket(defaultSocket)
}

// NewClientWithSocket connects via a specific socket path.
func NewClientWithSocket(socketPath string) (Client, error) {
	if _, err := os.Stat(socketPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("Docker socket not found at %s — is Docker installed?", socketPath)
	}

	transport := &http.Transport{
		DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
			return net.DialTimeout("unix", socketPath, requestTimeout)
		},
	}

	return &httpClient{
		client: &http.Client{Transport: transport, Timeout: 10 * time.Second},
		host:   "http://localhost",
	}, nil
}

func (d *httpClient) IsAvailable(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.host+"/"+apiVersion+"/_ping", http.NoBody)
	if err != nil {
		return false
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == http.StatusOK
}

// ListContainers fetches running containers. The filter query is URL-encoded
// JSON: {"status":["running"]}.
func (d *httpClient) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	url := d.host + "/" + apiVersion + "/containers/json?filters=%7B%22status%22%3A%5B%22running%22%5D%7D"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("building Docker request: %w", err)
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("can't reach Docker daemon — is it running?")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("permission denied — try adding your user to the 'docker' group")
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Docker API returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	var containers []ContainerInfo
	if err := json.NewDecoder(resp.Body).Decode(&containers); err != nil {
		return nil, fmt.Errorf("garbled Docker API response: %w", err)
	}

	return containers, nil
}
