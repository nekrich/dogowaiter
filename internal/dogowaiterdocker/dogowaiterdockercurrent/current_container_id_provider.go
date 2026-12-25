// DogowaiterDockerContainerIDProvider returns the current container ID. Used to discover "this" container.
package dogowaiterdockercurrent

import "os"

// DogowaiterDockerCurrentContainerIDProvider provides the container ID from the HOSTNAME environment variable.
type DogowaiterDockerCurrentContainerIDProvider struct{}

func (p DogowaiterDockerCurrentContainerIDProvider) ContainerID() string {
	return os.Getenv("HOSTNAME")
}

// DogowaiterDockerHostnameContainerIDProvider provides the container ID from the kernel hostname.
// Docker sets it to the short container ID, unless the service sets "hostname".
type DogowaiterDockerHostnameContainerIDProvider struct{}

func (p DogowaiterDockerHostnameContainerIDProvider) ContainerID() string {
	hostname, err := os.Hostname()
	if err != nil {
		return ""
	}
	return hostname
}
