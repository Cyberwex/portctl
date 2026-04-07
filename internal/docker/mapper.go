package docker

import (
	"context"
	"fmt"

	"github.com/Cyberwex/portctl/internal/scanner"
)

// PortMapping ties a host port to its Docker container.
type PortMapping struct {
	ContainerName string
	ContainerID   string
	Image         string
	Status        string
	HostPort      uint16
	ContainerPort uint16
}

// MapContainerPorts queries the Docker daemon and returns a map from host port
// to its PortMapping. Only containers with published host ports are included.
func MapContainerPorts(ctx context.Context, client Client) (map[uint16]PortMapping, error) {
	containers, err := client.ListContainers(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[uint16]PortMapping)
	for i := range containers {
		c := &containers[i]
		name := c.ShortName()
		for _, p := range c.Ports {
			if p.PublicPort == 0 {
				continue
			}
			result[p.PublicPort] = PortMapping{
				ContainerName: name,
				ContainerID:   c.ID,
				Image:         c.Image,
				Status:        c.Status,
				HostPort:      p.PublicPort,
				ContainerPort: p.PrivatePort,
			}
		}
	}

	return result, nil
}

// MergeDockerInfo enriches port entries with Docker container names.
// Entries whose port matches a Docker-published host port get the container
// name written into PortEntry.Docker.
func MergeDockerInfo(entries []scanner.PortEntry, mappings map[uint16]PortMapping) {
	for i := range entries {
		if m, ok := mappings[entries[i].Port]; ok {
			entries[i].Docker = m.ContainerName
		}
	}
}

// AddDockerOnlyPorts appends port entries for Docker containers that publish
// host ports not already present in the scan results (e.g. when the host
// scanner could not resolve them).
func AddDockerOnlyPorts(entries []scanner.PortEntry, mappings map[uint16]PortMapping) []scanner.PortEntry {
	existing := make(map[uint16]struct{}, len(entries))
	for i := range entries {
		existing[entries[i].Port] = struct{}{}
	}

	for hostPort, m := range mappings {
		if _, ok := existing[hostPort]; ok {
			continue
		}
		entries = append(entries, scanner.PortEntry{
			Port:        hostPort,
			Proto:       "tcp",
			ProcessName: m.Image,
			Docker:      m.ContainerName,
			State:       "LISTEN",
		})
	}

	return entries
}

// EnrichEntries is a convenience function that performs the full Docker
// enrichment pipeline: map ports, merge into existing entries, and add
// any Docker-only ports that the OS scanner missed.
func EnrichEntries(ctx context.Context, client Client, entries []scanner.PortEntry) ([]scanner.PortEntry, error) {
	if !client.IsAvailable(ctx) {
		return entries, fmt.Errorf("Docker daemon is not running")
	}

	mappings, err := MapContainerPorts(ctx, client)
	if err != nil {
		return entries, fmt.Errorf("reading Docker containers: %w", err)
	}

	MergeDockerInfo(entries, mappings)
	entries = AddDockerOnlyPorts(entries, mappings)

	return entries, nil
}
