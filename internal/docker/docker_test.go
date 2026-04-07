package docker

import (
	"context"
	"fmt"
	"testing"

	"github.com/Cyberwex/portctl/internal/scanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockDockerClient implements Client for testing.
type mockDockerClient struct {
	err        error
	containers []ContainerInfo
	available  bool
}

func (m *mockDockerClient) ListContainers(_ context.Context) ([]ContainerInfo, error) {
	return m.containers, m.err
}

func (m *mockDockerClient) IsAvailable(_ context.Context) bool {
	return m.available
}

func TestContainerInfo_ShortName(t *testing.T) {
	tests := []struct {
		name      string
		want      string
		container ContainerInfo
	}{
		{
			name:      "strips leading slash",
			container: ContainerInfo{ID: "abc123def456", Names: []string{"/myapp"}},
			want:      "myapp",
		},
		{
			name:      "no leading slash",
			container: ContainerInfo{ID: "abc123def456", Names: []string{"myapp"}},
			want:      "myapp",
		},
		{
			name:      "no names uses truncated ID",
			container: ContainerInfo{ID: "abc123def456789"},
			want:      "abc123def456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.container.ShortName())
		})
	}
}

func TestMapContainerPorts(t *testing.T) {
	client := &mockDockerClient{
		available: true,
		containers: []ContainerInfo{
			{
				ID:    "abc123def456789",
				Names: []string{"/webapp"},
				Image: "nginx:latest",
				State: "running",
				Ports: []ContainerPort{
					{PublicPort: 8080, PrivatePort: 80, Type: "tcp"},
					{PublicPort: 8443, PrivatePort: 443, Type: "tcp"},
				},
			},
			{
				ID:    "def456abc123789",
				Names: []string{"/db"},
				Image: "postgres:15",
				State: "running",
				Ports: []ContainerPort{
					{PublicPort: 5432, PrivatePort: 5432, Type: "tcp"},
					{PrivatePort: 5433, Type: "tcp"}, // No public port — should be skipped.
				},
			},
		},
	}

	mappings, err := MapContainerPorts(context.Background(), client)
	require.NoError(t, err)

	assert.Len(t, mappings, 3)

	m, ok := mappings[8080]
	require.True(t, ok)
	assert.Equal(t, "webapp", m.ContainerName)
	assert.Equal(t, "nginx:latest", m.Image)
	assert.Equal(t, uint16(80), m.ContainerPort)

	m, ok = mappings[5432]
	require.True(t, ok)
	assert.Equal(t, "db", m.ContainerName)

	_, ok = mappings[5433]
	assert.False(t, ok, "port without PublicPort should not be mapped")
}

func TestMapContainerPorts_Error(t *testing.T) {
	client := &mockDockerClient{
		available: true,
		err:       fmt.Errorf("connection refused"),
	}

	_, err := MapContainerPorts(context.Background(), client)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "connection refused")
}

func TestMergeDockerInfo(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 8080, ProcessName: "docker-proxy", State: "LISTEN"},
		{Port: 3000, ProcessName: "node", State: "LISTEN"},
		{Port: 5432, ProcessName: "docker-proxy", State: "LISTEN"},
	}

	mappings := map[uint16]PortMapping{
		8080: {ContainerName: "webapp", Image: "nginx:latest"},
		5432: {ContainerName: "db", Image: "postgres:15"},
	}

	MergeDockerInfo(entries, mappings)

	assert.Equal(t, "webapp", entries[0].Docker)
	assert.Equal(t, "", entries[1].Docker, "non-Docker port should stay empty")
	assert.Equal(t, "db", entries[2].Docker)
}

func TestAddDockerOnlyPorts(t *testing.T) {
	entries := []scanner.PortEntry{
		{Port: 8080, ProcessName: "docker-proxy", Docker: "webapp"},
	}

	mappings := map[uint16]PortMapping{
		8080: {ContainerName: "webapp", Image: "nginx:latest"},
		6379: {ContainerName: "cache", Image: "redis:7", HostPort: 6379, ContainerPort: 6379},
	}

	result := AddDockerOnlyPorts(entries, mappings)
	require.Len(t, result, 2)

	// The new entry should be for port 6379.
	var found bool
	for i := range result {
		if result[i].Port == 6379 {
			found = true
			assert.Equal(t, "cache", result[i].Docker)
			assert.Equal(t, "redis:7", result[i].ProcessName)
			assert.Equal(t, "tcp", result[i].Proto)
		}
	}
	assert.True(t, found, "Docker-only port 6379 should be added")
}

func TestEnrichEntries_Available(t *testing.T) {
	client := &mockDockerClient{
		available: true,
		containers: []ContainerInfo{
			{
				ID:    "abc123def456789",
				Names: []string{"/webapp"},
				Image: "nginx:latest",
				Ports: []ContainerPort{
					{PublicPort: 8080, PrivatePort: 80, Type: "tcp"},
				},
			},
		},
	}

	entries := []scanner.PortEntry{
		{Port: 8080, ProcessName: "docker-proxy", State: "LISTEN"},
		{Port: 3000, ProcessName: "node", State: "LISTEN"},
	}

	result, err := EnrichEntries(context.Background(), client, entries)
	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, "webapp", result[0].Docker)
	assert.Equal(t, "", result[1].Docker)
}

func TestEnrichEntries_NotAvailable(t *testing.T) {
	client := &mockDockerClient{available: false}

	entries := []scanner.PortEntry{
		{Port: 3000, ProcessName: "node"},
	}

	result, err := EnrichEntries(context.Background(), client, entries)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not running")
	// Entries should be returned unmodified.
	assert.Equal(t, entries, result)
}

func TestEnrichEntries_ListError(t *testing.T) {
	client := &mockDockerClient{
		available: true,
		err:       fmt.Errorf("permission denied"),
	}

	entries := []scanner.PortEntry{
		{Port: 3000, ProcessName: "node"},
	}

	result, err := EnrichEntries(context.Background(), client, entries)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "permission denied")
	assert.Equal(t, entries, result)
}

func TestEnrichEntries_AddsDockerOnlyPorts(t *testing.T) {
	client := &mockDockerClient{
		available: true,
		containers: []ContainerInfo{
			{
				ID:    "abc123def456789",
				Names: []string{"/redis"},
				Image: "redis:7",
				Ports: []ContainerPort{
					{PublicPort: 6379, PrivatePort: 6379, Type: "tcp"},
				},
			},
		},
	}

	// No existing entry for 6379 — should be added.
	entries := []scanner.PortEntry{
		{Port: 3000, ProcessName: "node", State: "LISTEN"},
	}

	result, err := EnrichEntries(context.Background(), client, entries)
	require.NoError(t, err)
	require.Len(t, result, 2)

	assert.Equal(t, uint16(6379), result[1].Port)
	assert.Equal(t, "redis", result[1].Docker)
	assert.Equal(t, "redis:7", result[1].ProcessName)
}
