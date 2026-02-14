package process

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// ProcessInfo holds information about a process using a port.
type ProcessInfo struct {
	PID        int32
	Name       string
	Port       int
	Protocol   string
	State      string
	CmdLine    string
	CPUPercent float64
	MemPercent float32
}

// processCache stores the process object for each PID to maintain state for CPU calculation.
var procCache = make(map[int32]*process.Process)

// GetProcesses returns a list of processes that are listening on ports or have established connections.
func GetProcesses() ([]ProcessInfo, error) {
	// Fetch all network connections (tcp and udp)
	connections, err := net.Connections("all")
	if err != nil {
		return nil, fmt.Errorf("failed to get connections: %w", err)
	}

	var processes []ProcessInfo
	seen := make(map[string]bool)
	
	// Create a set of PIDs seen in this iteration to clean up cache
	currentPIDs := make(map[int32]bool)

	for _, conn := range connections {
		// Filter for listening ports or established connections.
		if conn.Status != "LISTEN" && conn.Status != "ESTABLISHED" {
			continue
		}

		// Create a unique key to avoid duplicates if multiple sockets exist for same process/port
		key := fmt.Sprintf("%d-%d-%d", conn.Pid, conn.Laddr.Port, conn.Type)
		if seen[key] {
			continue
		}
		seen[key] = true
        
        if conn.Pid == 0 {
            // System process or insufficient permissions
            continue
        }
        
        currentPIDs[conn.Pid] = true

		// Check cache first
		proc, exists := procCache[conn.Pid]
		if !exists {
			var err error
			proc, err = process.NewProcess(conn.Pid)
			if err != nil {
				// Process might have ended
				continue
			}
			procCache[conn.Pid] = proc
		}

		name, err := proc.Name()
		if err != nil {
			name = "unknown"
		}
        
        cmdLine, err := proc.Cmdline()
        if err != nil {
            cmdLine = ""
        }
        
        cpu, err := proc.CPUPercent()
        if err != nil {
            cpu = 0
        }
        
        mem, err := proc.MemoryPercent()
        if err != nil {
            mem = 0
        }

		protocol := "TCP"
		if conn.Type == 2 { // UDP
			protocol = "UDP"
		}

		processes = append(processes, ProcessInfo{
			PID:        conn.Pid,
			Name:       name,
			Port:       int(conn.Laddr.Port),
			Protocol:   protocol,
			State:      conn.Status,
			CmdLine:    cmdLine,
			CPUPercent: cpu,
			MemPercent: mem,
		})
	}
	
	// Clean up cache for processes that are gone
	for pid := range procCache {
		if !currentPIDs[pid] {
			delete(procCache, pid)
		}
	}

	return processes, nil
}

// ProcessDetails holds comprehensive information about a process.
type ProcessDetails struct {
	ProcessInfo
	Cwd        string
	CreateTime int64
	OpenFiles  []string
	Environ    []string
}

// GetProcessDetails returns detailed information about a process.
func GetProcessDetails(base ProcessInfo) (*ProcessDetails, error) {
	proc, err := process.NewProcess(base.PID)
	if err != nil {
		return nil, fmt.Errorf("process not found: %w", err)
	}

	name, _ := proc.Name()
	cmdLine, _ := proc.Cmdline()
	cwd, _ := proc.Cwd()
	createTime, _ := proc.CreateTime()
	
	// Open Files (limit to top 10 to avoid overwhelming UI)
	openFiles, _ := proc.OpenFiles()
	var filePaths []string
	for i, f := range openFiles {
		if i >= 10 {
			break
		}
		filePaths = append(filePaths, f.Path)
	}
	
	environ, _ := proc.Environ()

	details := &ProcessDetails{
		ProcessInfo: base,
		Cwd:         cwd,
		CreateTime:  createTime,
		OpenFiles:   filePaths,
		Environ:     environ,
	}
	
	// Update mutable fields in case they changed
	details.Name = name
	details.CmdLine = cmdLine

	return details, nil
}

// KillProcess kills the process with the given PID.
func KillProcess(pid int32) error {
	proc, err := process.NewProcess(pid)
	if err != nil {
		return fmt.Errorf("process not found: %w", err)
	}
	return proc.Kill()
}
