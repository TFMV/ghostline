package core

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/shirou/gopsutil/v3/process"
)

// Tracer provides process and system call tracing capabilities
type Tracer struct {
	active bool
}

// NewTracer creates a new process tracer
func NewTracer() *Tracer {
	return &Tracer{}
}

// Start begins tracing the specified process
func (t *Tracer) Start(config TraceConfig) error {
	if t.active {
		return fmt.Errorf("tracer is already active")
	}

	t.active = true

	// Set up signal handling
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// Start tracing in a goroutine
	go func() {
		defer func() {
			t.active = false
		}()

		if err := t.tracePID(config); err != nil {
			log.Printf("Tracing error: %v", err)
		}
	}()

	// Wait for interrupt
	<-c
	fmt.Printf("\n🛑 Stopping tracer...\n")
	t.Stop()

	return nil
}

// Stop ends the tracing session
func (t *Tracer) Stop() {
	t.active = false
}

// tracePID traces a specific process ID
func (t *Tracer) tracePID(config TraceConfig) error {
	// Check if process exists
	if !t.processExists(config.PID) {
		return fmt.Errorf("process %d does not exist", config.PID)
	}

	fmt.Printf("📍 Process %d found\n", config.PID)

	if config.ShowTree {
		if err := t.showProcessTree(config.PID, config.MaxDepth); err != nil {
			log.Printf("Failed to show process tree: %v", err)
		}
	}

	if config.SysCalls {
		if err := t.traceSysCalls(config.PID); err != nil {
			log.Printf("Failed to trace syscalls: %v", err)
		}
	}

	// Main tracing loop
	for t.active {
		// TODO: Implement real-time process monitoring
		fmt.Printf("📊 PID %d: running\n", config.PID)

		// Check if process still exists
		if !t.processExists(config.PID) {
			fmt.Printf("⚰️  Process %d terminated\n", config.PID)
			break
		}

		// Sleep briefly to avoid overwhelming the system
		// time.Sleep(1 * time.Second)
	}

	return nil
}

// processExists checks if a process with the given PID exists
func (t *Tracer) processExists(pid int) bool {
	// Check if /proc/PID exists
	_, err := os.Stat(fmt.Sprintf("/proc/%d", pid))
	return err == nil
}

// showProcessTree displays the process tree for the given PID
func (t *Tracer) showProcessTree(pid int, maxDepth int) error {
	fmt.Printf("🌳 Process Tree for PID %d:\n", pid)
	fmt.Printf("└── %d (target)\n", pid)

	// TODO: Implement full process tree traversal
	children, err := t.getChildProcesses(pid)
	if err != nil {
		return err
	}

	for _, child := range children {
		fmt.Printf("    ├── %d (child)\n", child)
	}

	return nil
}

// getChildProcesses returns child process IDs for the given parent PID
func (t *Tracer) getChildProcesses(ppid int) ([]int, error) {
	proc, err := process.NewProcess(int32(ppid))
	if err != nil {
		return nil, err
	}

	children, err := proc.Children()
	if err != nil {
		return nil, err
	}

	var pids []int
	for _, child := range children {
		pids = append(pids, int(child.Pid))
	}

	return pids, nil
}

// traceSysCalls traces system calls for the given PID
func (t *Tracer) traceSysCalls(pid int) error {
	fmt.Printf("🔧 Starting syscall tracing for PID %d\n", pid)

	// TODO: Implement syscall tracing (ptrace or eBPF)
	log.Printf("Syscall tracing not yet fully implemented")

	return nil
}
