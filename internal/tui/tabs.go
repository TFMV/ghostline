package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// OverviewTab shows a summary of all system information
type OverviewTab struct {
	scrollOffset int
	dirty        bool
}

func (t *OverviewTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	return nil
}

func (t *OverviewTab) IsDirty() bool {
	return t.dirty
}

func (t *OverviewTab) SetDirty(dirty bool) {
	t.dirty = dirty
}

func (t *OverviewTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	content.WriteString("SYSTEM OVERVIEW\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n\n")

	// This would normally receive the overview data from the dashboard
	overviewData := map[string]interface{}{
		"processes": &ProcessData{Total: 156, Running: 23, Sleeping: 120, Zombie: 0},
		"network":   &NetworkData{Total: 45, Established: 12, Listening: 8},
		"alerts":    &AlertData{},
		"system":    &SystemData{},
	}

	if processData, ok := overviewData["processes"].(*ProcessData); ok {
		content.WriteString(fmt.Sprintf("PROCESSES: %d total (%d running, %d sleeping)\n",
			processData.Total, processData.Running, processData.Sleeping))
	}

	if networkData, ok := overviewData["network"].(*NetworkData); ok {
		content.WriteString(fmt.Sprintf("NETWORK: %d connections (%d established, %d listening)\n",
			networkData.Total, networkData.Established, networkData.Listening))
	}

	content.WriteString("\nRECENT ACTIVITY:\n")
	content.WriteString("- System monitoring active\n")
	content.WriteString("- No critical alerts\n")
	content.WriteString("- All monitors operational\n")

	return content.String()
}

func (t *OverviewTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	}
	return nil
}

// ProcessTab shows detailed process information
type ProcessTab struct {
	scrollOffset int
	sortBy       string // "pid", "name", "cpu", "memory"
	sortAsc      bool
	dirty        bool
}

func (t *ProcessTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	return nil
}

func (t *ProcessTab) IsDirty() bool {
	return t.dirty
}

func (t *ProcessTab) SetDirty(dirty bool) {
	t.dirty = dirty
}

func (t *ProcessTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	suspiciousStyle := lipgloss.NewStyle().Foreground(theme.Warning)

	content.WriteString(headerStyle.Render("ACTIVE PROCESSES"))
	content.WriteString(fmt.Sprintf(" (Sort: %s %s)\n", t.sortBy, map[bool]string{true: "↑", false: "↓"}[t.sortAsc]))
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Header row
	header := fmt.Sprintf("%-8s %-20s %-8s %-8s %-8s %-12s",
		"PID", "NAME", "STATUS", "CPU%", "MEM(MB)", "START TIME")
	content.WriteString(headerStyle.Render(header) + "\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Mock process data - this would come from the dashboard
	processes := []FastProcessInfo{
		{PID: 1234, Name: "ghostline", Status: "R", CPUPercent: 2.1, MemoryMB: 45.2, Suspicious: false},
		{PID: 5678, Name: "suspicious", Status: "S", CPUPercent: 85.3, MemoryMB: 128.5, Suspicious: true},
		{PID: 9012, Name: "systemd", Status: "S", CPUPercent: 0.1, MemoryMB: 8.1, Suspicious: false},
		{PID: 3456, Name: "bash", Status: "S", CPUPercent: 45.0, MemoryMB: 12.3, Suspicious: true},
	}

	// Sort processes
	t.sortProcesses(processes)

	// Display processes with pagination
	maxRows := height - 6
	start := t.scrollOffset
	end := start + maxRows
	if end > len(processes) {
		end = len(processes)
	}

	for i := start; i < end; i++ {
		proc := processes[i]
		line := fmt.Sprintf("%-8d %-20s %-8s %-8.1f %-8.1f %-12s",
			proc.PID, proc.Name, proc.Status, proc.CPUPercent, proc.MemoryMB, "12:34:56")

		if proc.Suspicious {
			line = suspiciousStyle.Render(line + " ⚠")
		}
		content.WriteString(line + "\n")
	}

	if len(processes) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d of %d processes", start+1, end, len(processes)))
	}

	return content.String()
}

func (t *ProcessTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	case "s":
		// Cycle through sort options
		switch t.sortBy {
		case "pid":
			t.sortBy = "name"
		case "name":
			t.sortBy = "cpu"
		case "cpu":
			t.sortBy = "memory"
		case "memory":
			t.sortBy = "pid"
		default:
			t.sortBy = "pid"
		}
	case "a":
		t.sortAsc = !t.sortAsc
	}
	return nil
}

func (t *ProcessTab) sortProcesses(processes []FastProcessInfo) {
	sort.Slice(processes, func(i, j int) bool {
		var less bool
		switch t.sortBy {
		case "name":
			less = processes[i].Name < processes[j].Name
		case "cpu":
			less = processes[i].CPUPercent < processes[j].CPUPercent
		case "memory":
			less = processes[i].MemoryMB < processes[j].MemoryMB
		default: // "pid"
			less = processes[i].PID < processes[j].PID
		}

		if t.sortAsc {
			return less
		}
		return !less
	})
}

// NetworkTab shows network connection information
type NetworkTab struct {
	scrollOffset int
	showAll      bool
	dirty        bool
}

func (t *NetworkTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	return nil
}

func (t *NetworkTab) IsDirty() bool {
	return t.dirty
}

func (t *NetworkTab) SetDirty(dirty bool) {
	t.dirty = dirty
}

func (t *NetworkTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	suspiciousStyle := lipgloss.NewStyle().Foreground(theme.Warning)

	filter := "ESTABLISHED only"
	if t.showAll {
		filter = "ALL"
	}

	content.WriteString(headerStyle.Render("NETWORK CONNECTIONS"))
	content.WriteString(fmt.Sprintf(" (%s)\n", filter))
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Header row
	header := fmt.Sprintf("%-6s %-20s %-20s %-12s %-8s",
		"PROTO", "LOCAL", "REMOTE", "STATE", "PID")
	content.WriteString(headerStyle.Render(header) + "\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Mock network data
	connections := []FastConnectionInfo{
		{LocalAddr: "0.0.0.0", LocalPort: 22, RemoteAddr: "", RemotePort: 0, Status: "LISTEN", PID: 1234},
		{LocalAddr: "127.0.0.1", LocalPort: 8080, RemoteAddr: "192.168.1.100", RemotePort: 54321, Status: "ESTABLISHED", PID: 5678, Suspicious: true},
		{LocalAddr: "0.0.0.0", LocalPort: 80, RemoteAddr: "", RemotePort: 0, Status: "LISTEN", PID: 9012},
		{LocalAddr: "192.168.1.10", LocalPort: 443, RemoteAddr: "1.1.1.1", RemotePort: 443, Status: "ESTABLISHED", PID: 3456},
	}

	// Filter connections if needed
	var filteredConnections []FastConnectionInfo
	for _, conn := range connections {
		if t.showAll || conn.Status == "ESTABLISHED" {
			filteredConnections = append(filteredConnections, conn)
		}
	}

	// Display connections with pagination
	maxRows := height - 6
	start := t.scrollOffset
	end := start + maxRows
	if end > len(filteredConnections) {
		end = len(filteredConnections)
	}

	for i := start; i < end; i++ {
		conn := filteredConnections[i]

		local := fmt.Sprintf("%s:%d", conn.LocalAddr, conn.LocalPort)
		remote := fmt.Sprintf("%s:%d", conn.RemoteAddr, conn.RemotePort)
		if conn.RemoteAddr == "" {
			remote = "*:*"
		}

		line := fmt.Sprintf("%-6s %-20s %-20s %-12s %-8d",
			"TCP", local, remote, conn.Status, conn.PID)

		if conn.Suspicious {
			line = suspiciousStyle.Render(line + " ⚠")
		}
		content.WriteString(line + "\n")
	}

	if len(filteredConnections) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d of %d connections", start+1, end, len(filteredConnections)))
	}

	return content.String()
}

func (t *NetworkTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	case "f":
		t.showAll = !t.showAll
		t.scrollOffset = 0
	}
	return nil
}

// FileTab shows filesystem activity
type FileTab struct {
	scrollOffset int
	dirty        bool
}

func (t *FileTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	return nil
}

func (t *FileTab) IsDirty() bool {
	return t.dirty
}

func (t *FileTab) SetDirty(dirty bool) {
	t.dirty = dirty
}

func (t *FileTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	suspiciousStyle := lipgloss.NewStyle().Foreground(theme.Warning)

	content.WriteString(headerStyle.Render("FILE SYSTEM ACTIVITY"))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Header row
	header := fmt.Sprintf("%-8s %-8s %-30s %-15s", "TIME", "EVENT", "PATH", "PROCESS")
	content.WriteString(headerStyle.Render(header) + "\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Mock file events
	events := []struct {
		Time       string
		Event      string
		Path       string
		Process    string
		Suspicious bool
	}{
		{"12:34:56", "WRITE", "/var/log/auth.log", "rsyslog", false},
		{"12:34:57", "READ", "/etc/passwd", "suspicious", true},
		{"12:34:58", "CREATE", "/tmp/temp_12345", "ghostline", false},
		{"12:34:59", "DELETE", "/tmp/old_file", "cleanup", false},
		{"12:35:00", "MODIFY", "/etc/hosts", "unknown", true},
	}

	maxRows := height - 6
	start := t.scrollOffset
	end := start + maxRows
	if end > len(events) {
		end = len(events)
	}

	for i := start; i < end; i++ {
		event := events[i]
		line := fmt.Sprintf("%-8s %-8s %-30s %-15s",
			event.Time, event.Event, event.Path, event.Process)

		if event.Suspicious {
			line = suspiciousStyle.Render(line + " ⚠")
		}
		content.WriteString(line + "\n")
	}

	if len(events) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d of %d events", start+1, end, len(events)))
	}

	return content.String()
}

func (t *FileTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	}
	return nil
}

// AlertTab shows security alerts
type AlertTab struct {
	scrollOffset int
	dirty        bool
}

func (t *AlertTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	return nil
}

func (t *AlertTab) IsDirty() bool {
	return t.dirty
}

func (t *AlertTab) SetDirty(dirty bool) {
	t.dirty = dirty
}

func (t *AlertTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	highStyle := lipgloss.NewStyle().Foreground(theme.Error).Bold(true)
	mediumStyle := lipgloss.NewStyle().Foreground(theme.Warning)
	lowStyle := lipgloss.NewStyle().Foreground(theme.Success)

	content.WriteString(headerStyle.Render("SECURITY ALERTS"))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Header row
	header := fmt.Sprintf("%-8s %-8s %-30s %-20s", "TIME", "LEVEL", "ALERT", "RULE")
	content.WriteString(headerStyle.Render(header) + "\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	// Mock alerts
	alerts := []struct {
		Time        string
		Severity    string
		Description string
		Rule        string
	}{
		{"12:34:56", "HIGH", "Suspicious process detected", "process-anomaly"},
		{"12:33:45", "MED", "Unusual network connection", "network-baseline"},
		{"12:32:12", "LOW", "Config file accessed", "file-watch"},
		{"12:30:33", "HIGH", "Privilege escalation attempt", "privilege-monitor"},
		{"12:28:44", "MED", "Unknown binary executed", "binary-validation"},
	}

	maxRows := height - 6
	start := t.scrollOffset
	end := start + maxRows
	if end > len(alerts) {
		end = len(alerts)
	}

	for i := start; i < end; i++ {
		alert := alerts[i]
		line := fmt.Sprintf("%-8s %-8s %-30s %-20s",
			alert.Time, alert.Severity, alert.Description, alert.Rule)

		switch alert.Severity {
		case "HIGH":
			line = highStyle.Render(line)
		case "MED":
			line = mediumStyle.Render(line)
		case "LOW":
			line = lowStyle.Render(line)
		}

		content.WriteString(line + "\n")
	}

	if len(alerts) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d of %d alerts", start+1, end, len(alerts)))
	}

	return content.String()
}

func (t *AlertTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	}
	return nil
}

// SystemTab shows system information and metrics
type SystemTab struct {
	scrollOffset int
	dirty        bool
}

func (t *SystemTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	return nil
}

func (t *SystemTab) IsDirty() bool {
	return t.dirty
}

func (t *SystemTab) SetDirty(dirty bool) {
	t.dirty = dirty
}

func (t *SystemTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)

	content.WriteString(headerStyle.Render("SYSTEM INFORMATION"))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n\n")

	// System metrics
	content.WriteString("SYSTEM METRICS:\n")
	content.WriteString("  Uptime:          2d 14h 32m\n")
	content.WriteString("  Load Average:    0.45, 0.32, 0.28\n")
	content.WriteString("  Memory Usage:    65% (4.2GB / 6.4GB)\n")
	content.WriteString("  Disk Usage:      45% (180GB / 400GB)\n")
	content.WriteString("  CPU Temperature: 45°C\n\n")

	content.WriteString("GHOSTLINE STATUS:\n")
	content.WriteString("  Monitoring:      Active\n")
	content.WriteString("  Rules Loaded:    12\n")
	content.WriteString("  Decoys Active:   3\n")
	content.WriteString("  Last Scan:       2 minutes ago\n")
	content.WriteString("  Database Size:   2.4MB\n\n")

	content.WriteString("RECENT ACTIVITY:\n")
	content.WriteString("  - Process monitor started\n")
	content.WriteString("  - Network scan completed\n")
	content.WriteString("  - 3 alerts processed\n")
	content.WriteString("  - System baseline updated\n")

	return content.String()
}

func (t *SystemTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	}
	return nil
}
