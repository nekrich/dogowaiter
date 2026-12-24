package dogowaiter

import (
	"testing"

	"dogowaiter/internal/dogowaiterdocker"
	"dogowaiter/internal/dogowaiterhealthfile"
	"dogowaiter/internal/dogowaiteroptions"
)

func stateWith(containers ...dogowaiterhealthfile.HealthContainer) *dogowaiterhealthfile.HealthCheckResult {
	state := buildState(containers)
	return &state
}

func TestNextStepForEvent(t *testing.T) {
	resolved := dogowaiterhealthfile.HealthContainer{ContainerID: "tracked", Container: "qbittorrent", IsReady: false}
	unresolved := dogowaiterhealthfile.HealthContainer{ContainerID: "", Container: "sabnzbd", Reason: dogowaiterdocker.ReasonNotStarted}

	start := func(id string) dogowaiterdocker.DogowaiterDockerEvent {
		return dogowaiterdocker.DogowaiterDockerEvent{UpdateHealthCheckResult: true, ContainerID: id}
	}

	tests := []struct {
		name  string
		state *dogowaiterhealthfile.HealthCheckResult
		event dogowaiterdocker.DogowaiterDockerEvent
		want  eventStep
	}{
		{"create or destroy resolves again", stateWith(resolved), dogowaiterdocker.DogowaiterDockerEvent{ReloadConfig: true, ContainerID: "other"}, eventStepResolve},
		{"tracked container is checked again", stateWith(resolved, unresolved), start("tracked"), eventStepUpdate},
		// The bug: a dependency that was not running at startup was never found.
		{"untracked start with a missing dependency resolves again", stateWith(resolved, unresolved), start("new-sabnzbd"), eventStepResolve},
		{"untracked start when all dependencies have a container is ignored", stateWith(resolved), start("unrelated"), eventStepIgnore},
		{"event without a container ID is ignored", stateWith(unresolved), start(""), eventStepIgnore},
		{"event that is not an update is ignored", stateWith(unresolved), dogowaiterdocker.DogowaiterDockerEvent{ContainerID: "x"}, eventStepIgnore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextStepForEvent(tt.state, tt.event); got != tt.want {
				t.Errorf("nextStepForEvent() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The label dependencies must be added to the base dependencies each time, without duplicates.
func TestMergeDependencies(t *testing.T) {
	base := []dogowaiteroptions.DogowaiterConfigurationDependency{{Name: "adguard", Stack: "media-local"}}
	fromLabels := []dogowaiteroptions.DogowaiterConfigurationDependency{
		{Name: "qbittorrent"},
		{Name: "adguard", Stack: "media-local"},
		{Name: "sabnzbd"},
		{Name: "qbittorrent"},
	}
	got := mergeDependencies(base, fromLabels)
	want := []dogowaiteroptions.DogowaiterConfigurationDependency{
		{Name: "adguard", Stack: "media-local"},
		{Name: "qbittorrent"},
		{Name: "sabnzbd"},
	}
	if len(got) != len(want) {
		t.Fatalf("mergeDependencies() = %v, want %v", got, want)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("mergeDependencies()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	if len(base) != 1 {
		t.Errorf("mergeDependencies() changed base: %v", base)
	}
}

func TestMergeDependencies_noBase(t *testing.T) {
	got := mergeDependencies(nil, []dogowaiteroptions.DogowaiterConfigurationDependency{{Name: "web"}})
	if len(got) != 1 || got[0].Name != "web" {
		t.Errorf("mergeDependencies(nil, [web]) = %v", got)
	}
}
