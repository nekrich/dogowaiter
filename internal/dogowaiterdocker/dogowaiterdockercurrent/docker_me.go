package dogowaiterdockercurrent

import (
	"context"
	"log/slog"
	"slices"

	"github.com/docker/docker/api/types/container"
)

const (
	dockerComposeProjectLabel = "com.docker.compose.project"
)

// DogowaiterDockerInfo provides information about the current container.
type DogowaiterDockerInfo struct {
	ContainerInspecter  DogowaiterDockerContainerInspector
	ContainerIDProvider DogowaiterDockerContainerIDProvider
	// FallbackContainerIDProvider is used when the container from ContainerIDProvider cannot be inspected.
	// For example, the HOSTNAME environment variable can come from an env file and have a different value.
	FallbackContainerIDProvider DogowaiterDockerContainerIDProvider
	Logger                      *slog.Logger
	container                   *container.InspectResponse
	stackName                   string
}

// candidateContainerIDs returns the IDs to try for the current container, without empty or repeated values.
func (info *DogowaiterDockerInfo) candidateContainerIDs() []string {
	var ids []string
	for _, provider := range []DogowaiterDockerContainerIDProvider{info.ContainerIDProvider, info.FallbackContainerIDProvider} {
		if provider == nil {
			continue
		}
		if id := provider.ContainerID(); id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (info *DogowaiterDockerInfo) getCurrentContainer(ctx context.Context) *container.InspectResponse {
	if info.container != nil {
		return info.container
	}
	if info.ContainerInspecter == nil {
		return nil
	}
	logger := info.Logger
	ids := info.candidateContainerIDs()
	if len(ids) == 0 {
		logger.Debug("no container ID: HOSTNAME and the hostname are empty")
		return nil
	}
	var inspect container.InspectResponse
	var err error
	for _, id := range ids {
		inspect, err = info.ContainerInspecter.ContainerInspect(ctx, id)
		if err == nil {
			break
		}
		logger.Warn("failed to inspect current container", "id", id, "error", err)
	}
	if err != nil {
		logger.Error("failed to inspect container", "error", err)
		return nil
	}
	info.container = &inspect
	return &inspect
}

func (info *DogowaiterDockerInfo) GetStackName(ctx context.Context) string {
	if info.stackName != "" {
		return info.stackName
	}
	c := info.getCurrentContainer(ctx)
	if c == nil {
		return ""
	}
	if c.Config != nil {
		if label, ok := c.Config.Labels[dockerComposeProjectLabel]; ok {
			info.stackName = label
		}
	}
	return info.stackName
}
