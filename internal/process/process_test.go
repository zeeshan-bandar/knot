package process

import (
	"testing"
)

func TestGetProcesses(t *testing.T) {
	procs, err := GetProcesses()
	if err != nil {
		t.Fatalf("GetProcesses() failed: %v", err)
	}

	if len(procs) == 0 {
		t.Log("No processes found, which might be expected on some environments or if no listening ports.")
	} else {
		t.Logf("Found %d processes", len(procs))
		for _, p := range procs {
			if p.PID == 0 {
				continue // PID 0 is valid for system but generally we test user processes
			}
			if p.Port <= 0 {
				t.Errorf("Process %d has invalid port: %d", p.PID, p.Port)
			}
		}
	}
}
