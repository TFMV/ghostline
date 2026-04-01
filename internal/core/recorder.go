package core

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
	"go.etcd.io/bbolt"
)

// Recorder captures system state snapshots
type Recorder struct {
	db       *bbolt.DB
	filename string
	active   bool
	mu       sync.RWMutex

	// Monitors
	procMonitor *ProcessMonitor
	netMonitor  *NetworkMonitor
	fsMonitor   *FilesystemMonitor

	// Statistics
	stats RecordingStats
}

// RecordingStats tracks recording metrics
type RecordingStats struct {
	ProcessCount   int       `json:"process_count"`
	NetworkEvents  int       `json:"network_events"`
	FileEvents     int       `json:"file_events"`
	RuleViolations int       `json:"rule_violations"`
	FileSizeMB     float64   `json:"file_size_mb"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
}

// NewRecorder creates a new system state recorder
func NewRecorder(filename string) *Recorder {
	return &Recorder{
		filename: filename,
		stats:    RecordingStats{StartTime: time.Now()},
	}
}

// Initialize sets up the recorder database and monitors
func (r *Recorder) Initialize() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Open BoltDB database
	db, err := bbolt.Open(r.filename, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	r.db = db

	// Create buckets
	return r.db.Update(func(tx *bbolt.Tx) error {
		buckets := []string{"processes", "network", "filesystem", "events", "metadata"}
		for _, bucket := range buckets {
			if _, err := tx.CreateBucketIfNotExists([]byte(bucket)); err != nil {
				return fmt.Errorf("failed to create bucket %s: %w", bucket, err)
			}
		}
		return nil
	})
}

// Start begins recording system state
func (r *Recorder) Start(targetPID int, ruleFiles []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.active {
		return fmt.Errorf("recorder is already active")
	}

	// Initialize monitors
	r.procMonitor = NewProcessMonitor(r.db, targetPID)
	r.netMonitor = NewNetworkMonitor(r.db)
	r.fsMonitor = NewFilesystemMonitor(r.db)

	// Load rules if specified
	if len(ruleFiles) > 0 {
		// TODO: Implement rule loading
		log.Printf("Rule files specified but not yet implemented: %v", ruleFiles)
	}

	// Start monitoring
	if err := r.procMonitor.Start(); err != nil {
		return fmt.Errorf("failed to start process monitor: %w", err)
	}

	if err := r.netMonitor.Start(); err != nil {
		return fmt.Errorf("failed to start network monitor: %w", err)
	}

	if err := r.fsMonitor.Start(); err != nil {
		return fmt.Errorf("failed to start filesystem monitor: %w", err)
	}

	r.active = true
	r.stats.StartTime = time.Now()

	// Record initial snapshot
	return r.recordSnapshot("initial")
}

// Stop ends recording and finalizes the database
func (r *Recorder) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.active {
		return nil
	}

	// Stop monitors
	if r.procMonitor != nil {
		r.procMonitor.Stop()
	}
	if r.netMonitor != nil {
		r.netMonitor.Stop()
	}
	if r.fsMonitor != nil {
		r.fsMonitor.Stop()
	}

	// Record final snapshot
	_ = r.recordSnapshot("final")

	r.active = false
	r.stats.EndTime = time.Now()

	// Update statistics
	return r.updateStats()
}

// Close closes the database connection
func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

// GetSummary returns recording statistics
func (r *Recorder) GetSummary() RecordingStats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Update file size
	if stat, err := os.Stat(r.filename); err == nil {
		r.stats.FileSizeMB = float64(stat.Size()) / (1024 * 1024)
	}

	return r.stats
}

// recordSnapshot captures a point-in-time system snapshot
func (r *Recorder) recordSnapshot(label string) error {
	snapshot := SystemSnapshot{
		Timestamp: time.Now(),
		Label:     label,
		Processes: r.captureProcesses(),
		Network:   r.captureNetwork(),
		Mounts:    r.captureMounts(),
	}

	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte("events"))
		key := fmt.Sprintf("snapshot_%d_%s", snapshot.Timestamp.Unix(), label)

		data, err := json.Marshal(snapshot)
		if err != nil {
			return err
		}

		return bucket.Put([]byte(key), data)
	})
}

// captureProcesses gets current process information
func (r *Recorder) captureProcesses() []ProcessInfo {
	var processes []ProcessInfo

	pids, err := process.Pids()
	if err != nil {
		log.Printf("Failed to get PIDs: %v", err)
		return processes
	}

	for _, pid := range pids {
		proc, err := process.NewProcess(pid)
		if err != nil {
			continue
		}

		name, _ := proc.Name()
		cmdline, _ := proc.Cmdline()
		ppid, _ := proc.Ppid()
		status, _ := proc.Status()
		createTime, _ := proc.CreateTime()

		processes = append(processes, ProcessInfo{
			PID:        int(pid),
			PPID:       int(ppid),
			Name:       name,
			Cmdline:    cmdline,
			Status:     status[0],
			CreateTime: time.Unix(createTime/1000, 0),
		})

		r.stats.ProcessCount++
	}

	return processes
}

// captureNetwork gets current network state
func (r *Recorder) captureNetwork() []NetworkInfo {
	conns, err := net.Connections("all")
	if err != nil {
		log.Printf("Failed to get network connections: %v", err)
		return []NetworkInfo{}
	}

	var infos []NetworkInfo
	for _, conn := range conns {
		proc, _ := process.NewProcess(conn.Pid)
		procName := ""
		if proc != nil {
			procName, _ = proc.Name()
		}

		protocol := "tcp"
		if conn.Family == syscall.AF_UNIX {
			protocol = "unix"
		}

		infos = append(infos, NetworkInfo{
			Protocol:    protocol,
			LocalAddr:   conn.Laddr.IP,
			LocalPort:   int(conn.Laddr.Port),
			RemoteAddr:  conn.Raddr.IP,
			RemotePort:  int(conn.Raddr.Port),
			State:       conn.Status,
			PID:         int(conn.Pid),
			ProcessName: procName,
		})
		r.stats.NetworkEvents++
	}

	return infos
}

// captureMounts gets current mount information
func (r *Recorder) captureMounts() []MountInfo {
	content, err := os.ReadFile("/proc/mounts")
	if err != nil {
		log.Printf("Failed to read mounts: %v", err)
		return []MountInfo{}
	}

	lines := strings.Split(string(content), "\n")
	var mounts []MountInfo

	for _, line := range lines {
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		mounts = append(mounts, MountInfo{
			Device:  fields[0],
			Path:    fields[1],
			Type:    fields[2],
			Options: strings.Split(fields[3], ","),
		})
	}

	return mounts
}

// updateStats updates recording statistics
func (r *Recorder) updateStats() error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte("metadata"))
		data, err := json.Marshal(r.stats)
		if err != nil {
			return err
		}
		return bucket.Put([]byte("stats"), data)
	})
}
