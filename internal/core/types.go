package core

import (
	"fmt"
	"os"
	"time"
)

// SystemSnapshot represents a point-in-time system state
type SystemSnapshot struct {
	Timestamp time.Time     `json:"timestamp"`
	Label     string        `json:"label"`
	Processes []ProcessInfo `json:"processes"`
	Network   []NetworkInfo `json:"network"`
	Mounts    []MountInfo   `json:"mounts"`
}

// ProcessInfo contains detailed process information
type ProcessInfo struct {
	PID        int       `json:"pid"`
	PPID       int       `json:"ppid"`
	Name       string    `json:"name"`
	Cmdline    string    `json:"cmdline"`
	Status     string    `json:"status"`
	CreateTime time.Time `json:"create_time"`
	UID        int       `json:"uid,omitempty"`
	GID        int       `json:"gid,omitempty"`
	Memory     uint64    `json:"memory,omitempty"`
	CPU        float64   `json:"cpu,omitempty"`
	Threads    int       `json:"threads,omitempty"`
}

// NetworkInfo contains network connection details
type NetworkInfo struct {
	Protocol    string `json:"protocol"`
	LocalAddr   string `json:"local_addr"`
	LocalPort   int    `json:"local_port"`
	RemoteAddr  string `json:"remote_addr"`
	RemotePort  int    `json:"remote_port"`
	State       string `json:"state"`
	PID         int    `json:"pid"`
	ProcessName string `json:"process_name"`
}

// MountInfo contains filesystem mount information
type MountInfo struct {
	Device     string   `json:"device"`
	Path       string   `json:"path"`
	Type       string   `json:"type"`
	Options    []string `json:"options"`
	Suspicious bool     `json:"suspicious,omitempty"`
}

// FileInfo contains file system event information
type FileInfo struct {
	Path      string    `json:"path"`
	Event     string    `json:"event"`
	PID       int       `json:"pid"`
	Process   string    `json:"process"`
	Timestamp time.Time `json:"timestamp"`
	Size      int64     `json:"size,omitempty"`
	Mode      string    `json:"mode,omitempty"`
	Entropy   float64   `json:"entropy,omitempty"`
}

// Alert represents a security alert
type Alert struct {
	ID          string                 `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	Severity    string                 `json:"severity"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	RuleName    string                 `json:"rule_name"`
	Process     *ProcessInfo           `json:"process,omitempty"`
	Network     *NetworkInfo           `json:"network,omitempty"`
	File        *FileInfo              `json:"file,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// Format returns a formatted string representation of the alert
func (a Alert) Format() string {
	return fmt.Sprintf("[%s] %s: %s (Rule: %s)",
		a.Severity, a.Title, a.Description, a.RuleName)
}

// TraceConfig defines configuration for process tracing
type TraceConfig struct {
	PID        int
	ShowTree   bool
	SysCalls   bool
	MaxDepth   int
	FollowFork bool
}

// ReplayConfig defines configuration for snapshot replay
type ReplayConfig struct {
	StartTime string
	EndTime   string
	Speed     float64
	Filter    string
}

// ReplayInfo contains metadata about a recording
type ReplayInfo struct {
	Duration   time.Duration `json:"duration"`
	EventCount int           `json:"event_count"`
	StartTime  time.Time     `json:"start_time"`
	EndTime    time.Time     `json:"end_time"`
}

// DiffResult contains the result of comparing two snapshots
type DiffResult struct {
	From              string        `json:"from"`
	To                string        `json:"to"`
	ProcessChanges    []ProcessDiff `json:"process_changes"`
	NetworkChanges    []NetworkDiff `json:"network_changes"`
	FilesystemChanges []FileDiff    `json:"filesystem_changes"`
	Summary           DiffSummary   `json:"summary"`
}

// ProcessDiff represents changes in process state
type ProcessDiff struct {
	Type    string       `json:"type"` // "added", "removed", "modified"
	PID     int          `json:"pid"`
	Before  *ProcessInfo `json:"before,omitempty"`
	After   *ProcessInfo `json:"after,omitempty"`
	Changes []string     `json:"changes,omitempty"`
}

// NetworkDiff represents changes in network state
type NetworkDiff struct {
	Type   string       `json:"type"`
	Before *NetworkInfo `json:"before,omitempty"`
	After  *NetworkInfo `json:"after,omitempty"`
}

// FileDiff represents changes in filesystem state
type FileDiff struct {
	Type   string    `json:"type"`
	Path   string    `json:"path"`
	Before *FileInfo `json:"before,omitempty"`
	After  *FileInfo `json:"after,omitempty"`
}

// DiffSummary provides high-level diff statistics
type DiffSummary struct {
	ProcessesAdded   int `json:"processes_added"`
	ProcessesRemoved int `json:"processes_removed"`
	ProcessesChanged int `json:"processes_changed"`
	NetworkAdded     int `json:"network_added"`
	NetworkRemoved   int `json:"network_removed"`
	FilesChanged     int `json:"files_changed"`
	TotalChanges     int `json:"total_changes"`
}

// ScanResults contains security scan findings
type ScanResults struct {
	HighEntropyFiles []EntropyFile   `json:"high_entropy_files"`
	ModifiedELFs     []ELFFile       `json:"modified_elfs"`
	SuspiciousMounts []MountInfo     `json:"suspicious_mounts"`
	FIFOInjections   []FIFOInjection `json:"fifo_injections"`
	Timestamp        time.Time       `json:"timestamp"`
	ScanPath         string          `json:"scan_path"`
}

// EntropyFile represents a high-entropy binary file
type EntropyFile struct {
	Path    string  `json:"path"`
	Entropy float64 `json:"entropy"`
	Size    int64   `json:"size"`
}

// ELFFile represents a modified ELF binary
type ELFFile struct {
	Path         string `json:"path"`
	Modification string `json:"modification"`
	Expected     string `json:"expected,omitempty"`
	Actual       string `json:"actual,omitempty"`
}

// FIFOInjection represents a FIFO-based injection attack
type FIFOInjection struct {
	Path string `json:"path"`
	PID  int    `json:"pid"`
	Type string `json:"type"`
}

// WriteToFile is a utility function for writing content to files
func WriteToFile(filename string, content string) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	_, err = f.WriteString(content)
	if err != nil {
		return fmt.Errorf("failed to write content: %w", err)
	}
	return nil
}

// LogAlert logs an alert to the specified file
func LogAlert(filename string, alert Alert) error {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	line := alert.Format() + "\n"
	_, err = f.WriteString(line)
	if err != nil {
		return fmt.Errorf("failed to write alert: %w", err)
	}
	return nil
}
