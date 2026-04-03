package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/TFMV/ghostline/internal/core"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type OverviewTab struct {
	scrollOffset int
	dirty        bool
}

func (t *OverviewTab) Update(data interface{}) tea.Cmd { t.dirty = true; return nil }
func (t *OverviewTab) IsDirty() bool                   { return t.dirty }
func (t *OverviewTab) SetDirty(dirty bool)             { t.dirty = dirty }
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

func (t *OverviewTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Primary)
	warnStyle := lipgloss.NewStyle().Foreground(theme.Warning).Bold(true)

	content.WriteString(headerStyle.Render("SYSTEM OVERVIEW"))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	content.WriteString(fmt.Sprintf("\n%s\n", sectionStyle.Render("PROCESSES")))
	content.WriteString(fmt.Sprintf("  Total:    %d\n", 156))
	content.WriteString(fmt.Sprintf("  Running:  %d\n", 23))
	content.WriteString(fmt.Sprintf("  Sleeping: %d\n", 120))
	content.WriteString(fmt.Sprintf("  %s\n", warnStyle.Render("  ⚠ Suspicious: 3")))

	content.WriteString(fmt.Sprintf("\n%s\n", sectionStyle.Render("NETWORK")))
	content.WriteString(fmt.Sprintf("  Total:       %d\n", 45))
	content.WriteString(fmt.Sprintf("  Established: %d\n", 12))
	content.WriteString(fmt.Sprintf("  Listening:   %d\n", 8))
	content.WriteString(fmt.Sprintf("  %s\n", warnStyle.Render("  ⚠ Suspicious: 2")))

	content.WriteString(fmt.Sprintf("\n%s\n", sectionStyle.Render("ALERTS")))
	highStyle := lipgloss.NewStyle().Foreground(theme.Error).Bold(true)
	medStyle := lipgloss.NewStyle().Foreground(theme.Warning)
	content.WriteString(fmt.Sprintf("  Total:   %d\n", 5))
	content.WriteString(fmt.Sprintf("  %s\n", highStyle.Render("  HIGH:   2")))
	content.WriteString(fmt.Sprintf("  %s\n", medStyle.Render("  MEDIUM: 2")))
	content.WriteString(fmt.Sprintf("  Low:    %d\n", 1))

	content.WriteString(fmt.Sprintf("\n%s\n", sectionStyle.Render("SYSTEM")))
	content.WriteString(fmt.Sprintf("  Memory: %.1f%%\n", 65.0))
	content.WriteString(fmt.Sprintf("  Disk:   %.1f%%\n", 45.0))

	return content.String()
}

type ProcessTab struct {
	scrollOffset int
	sortBy       string
	sortAsc      bool
	selectedPID  int32
	showDetail   bool
	detailPID    int32
	dirty        bool
}

func (t *ProcessTab) Update(data interface{}) tea.Cmd { t.dirty = true; return nil }
func (t *ProcessTab) IsDirty() bool                   { return t.dirty }
func (t *ProcessTab) SetDirty(dirty bool)             { t.dirty = dirty }

func (t *ProcessTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		t.scrollOffset++
	case "s":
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
	case "enter":
		if t.selectedPID > 0 {
			t.showDetail = true
			t.detailPID = t.selectedPID
		}
	case "escape":
		t.showDetail = false
	}
	return nil
}

func (t *ProcessTab) sortProcesses(p []FastProcessInfo) {
	sort.Slice(p, func(i, j int) bool {
		var less bool
		switch t.sortBy {
		case "name":
			less = p[i].Name < p[j].Name
		case "cpu":
			less = p[i].CPUPercent < p[j].CPUPercent
		case "memory":
			less = p[i].MemoryMB < p[j].MemoryMB
		default:
			less = p[i].PID < p[j].PID
		}
		if t.sortAsc {
			return less
		}
		return !less
	})
}

func (t *ProcessTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	suspiciousStyle := lipgloss.NewStyle().Foreground(theme.Warning).Bold(true)
	selectedStyle := lipgloss.NewStyle().Foreground(theme.Primary).Background(theme.Secondary)

	content.WriteString(headerStyle.Render("PROCESSES"))
	content.WriteString(fmt.Sprintf(" [Sort:%s %s]", t.sortBy, map[bool]string{true: "↑", false: "↓"}[t.sortAsc]))
	content.WriteString(" [s]Sort [a]Asc [Enter]Details\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	headerFmt := "%-8s %-20s %-8s %-8s %-8s %-12s"
	content.WriteString(headerStyle.Render(fmt.Sprintf(headerFmt, "PID", "NAME", "STATUS", "CPU%", "MEM(MB)", "START")))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	processes := []FastProcessInfo{
		{PID: 1234, Name: "ghostline", Status: "R", CPUPercent: 2.1, MemoryMB: 45.2, Suspicious: false},
		{PID: 5678, Name: "nc", Status: "S", CPUPercent: 85.3, MemoryMB: 128.5, Suspicious: true},
		{PID: 9012, Name: "systemd", Status: "S", CPUPercent: 0.1, MemoryMB: 8.1, Suspicious: false},
		{PID: 3456, Name: "bash", Status: "S", CPUPercent: 45.0, MemoryMB: 12.3, Suspicious: true},
		{PID: 7890, Name: "netcat", Status: "R", CPUPercent: 12.5, MemoryMB: 5.2, Suspicious: true},
	}

	t.sortProcesses(processes)

	maxRows := height - 8
	start := t.scrollOffset
	end := start + maxRows
	if end > len(processes) {
		end = len(processes)
	}

	for i := start; i < end; i++ {
		proc := processes[i]
		line := fmt.Sprintf("%-8d %-20s %-8s %-8.1f %-8.1f %-12s",
			proc.PID, proc.Name, proc.Status, proc.CPUPercent, proc.MemoryMB, "12:34:56")

		if int32(proc.PID) == t.selectedPID {
			line = selectedStyle.Render(line)
		} else if proc.Suspicious {
			line = suspiciousStyle.Render(line + " ⚠")
		}
		content.WriteString(line + "\n")
	}

	if len(processes) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d/%d | [↑↓]Scroll [s]Sort", start+1, end, len(processes)))
	}

	if t.showDetail && t.detailPID > 0 {
		content.WriteString("\n" + headerStyle.Render("PROCESS DETAILS"))
		content.WriteString("\n" + strings.Repeat("─", width-4) + "\n")
		detailStyle := lipgloss.NewStyle().Foreground(theme.Muted)
		for _, p := range processes {
			if int32(p.PID) == t.detailPID {
				content.WriteString(fmt.Sprintf("  PID:      %d\n", p.PID))
				content.WriteString(fmt.Sprintf("  Name:     %s\n", p.Name))
				content.WriteString(fmt.Sprintf("  Status:   %s\n", p.Status))
				content.WriteString(fmt.Sprintf("  CPU:      %.1f%%\n", p.CPUPercent))
				content.WriteString(fmt.Sprintf("  Memory:   %.1f MB\n", p.MemoryMB))
				if p.Suspicious {
					content.WriteString(fmt.Sprintf("  %s\n", suspiciousStyle.Render("  WARNING: Suspicious process")))
				}
				break
			}
		}
		content.WriteString(fmt.Sprintf("\n  %s\n", detailStyle.Render("  [Escape] Close")))
	}

	return content.String()
}

type NetworkTab struct {
	scrollOffset  int
	showAll       bool
	selectedConn  int
	showDetail    bool
	detailConnIdx int
	dirty         bool
}

func (t *NetworkTab) Update(data interface{}) tea.Cmd { t.dirty = true; return nil }
func (t *NetworkTab) IsDirty() bool                   { return t.dirty }
func (t *NetworkTab) SetDirty(dirty bool)             { t.dirty = dirty }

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
	case "enter":
		if t.selectedConn >= 0 {
			t.showDetail = true
			t.detailConnIdx = t.selectedConn
		}
	case "escape":
		t.showDetail = false
	}
	return nil
}

func (t *NetworkTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	suspiciousStyle := lipgloss.NewStyle().Foreground(theme.Warning).Bold(true)
	detailStyle := lipgloss.NewStyle().Foreground(theme.Muted)

	filter := "ESTABLISHED"
	if t.showAll {
		filter = "ALL"
	}

	content.WriteString(headerStyle.Render("NETWORK"))
	content.WriteString(fmt.Sprintf(" [Filter:%s] [f]Toggle\n", filter))
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	headerFmt := "%-6s %-22s %-22s %-12s %-8s"
	content.WriteString(headerStyle.Render(fmt.Sprintf(headerFmt, "PROTO", "LOCAL", "REMOTE", "STATE", "PID")))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	connections := []FastConnectionInfo{
		{LocalAddr: "0.0.0.0", LocalPort: 22, RemoteAddr: "", RemotePort: 0, Status: "LISTEN", PID: 1234, ProcessName: "sshd"},
		{LocalAddr: "127.0.0.1", LocalPort: 8080, RemoteAddr: "192.168.1.100", RemotePort: 4444, Status: "ESTABLISHED", PID: 5678, ProcessName: "nc", Suspicious: true},
		{LocalAddr: "0.0.0.0", LocalPort: 80, RemoteAddr: "", RemotePort: 0, Status: "LISTEN", PID: 9012, ProcessName: "apache2"},
		{LocalAddr: "192.168.1.10", LocalPort: 443, RemoteAddr: "1.1.1.1", RemotePort: 443, Status: "ESTABLISHED", PID: 3456, ProcessName: "chrome"},
		{LocalAddr: "0.0.0.0", LocalPort: 4444, RemoteAddr: "", RemotePort: 0, Status: "LISTEN", PID: 9999, ProcessName: "unknown", Suspicious: true},
	}

	maxRows := height - 8
	start := t.scrollOffset
	end := start + maxRows
	if end > len(connections) {
		end = len(connections)
	}

	for i := start; i < end; i++ {
		conn := connections[i]
		local := fmt.Sprintf("%s:%d", conn.LocalAddr, conn.LocalPort)
		remote := fmt.Sprintf("%s:%d", conn.RemoteAddr, conn.RemotePort)
		if conn.RemoteAddr == "" {
			remote = "*"
		}

		line := fmt.Sprintf("%-6s %-22s %-22s %-12s %-8d",
			"TCP", local, remote, conn.Status, conn.PID)

		if conn.Suspicious {
			line = suspiciousStyle.Render(line + " ⚠")
		}
		content.WriteString(line + "\n")
	}

	if len(connections) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d/%d | [↑↓]Scroll [f]Filter", start+1, end, len(connections)))
	}

	if t.showDetail && t.detailConnIdx >= 0 && t.detailConnIdx < len(connections) {
		c := connections[t.detailConnIdx]
		content.WriteString("\n" + headerStyle.Render("CONNECTION DETAILS"))
		content.WriteString("\n" + strings.Repeat("─", width-4) + "\n")
		content.WriteString(fmt.Sprintf("  Local:     %s:%d\n", c.LocalAddr, c.LocalPort))
		content.WriteString(fmt.Sprintf("  Remote:    %s:%d\n", c.RemoteAddr, c.RemotePort))
		content.WriteString(fmt.Sprintf("  State:     %s\n", c.Status))
		content.WriteString(fmt.Sprintf("  PID:       %d\n", c.PID))
		content.WriteString(fmt.Sprintf("  Process:   %s\n", c.ProcessName))
		content.WriteString(fmt.Sprintf("  Protocol:  %s\n", "TCP"))
		if c.Suspicious {
			content.WriteString(fmt.Sprintf("  %s\n", suspiciousStyle.Render("  WARNING: Suspicious port (4444)")))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render("  Reason: Commonly used by reverse shells")))
		}
		content.WriteString(fmt.Sprintf("\n  %s\n", detailStyle.Render("[Escape] Close")))
	}

	return content.String()
}

type FileTab struct {
	scrollOffset int
	dirty        bool
}

func (t *FileTab) Update(data interface{}) tea.Cmd { t.dirty = true; return nil }
func (t *FileTab) IsDirty() bool                   { return t.dirty }
func (t *FileTab) SetDirty(dirty bool)             { t.dirty = dirty }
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

func (t *FileTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	suspiciousStyle := lipgloss.NewStyle().Foreground(theme.Warning)

	content.WriteString(headerStyle.Render("FILESYSTEM EVENTS"))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	headerFmt := "%-8s %-8s %-35s %-15s"
	content.WriteString(headerStyle.Render(fmt.Sprintf(headerFmt, "TIME", "EVENT", "PATH", "PROCESS")))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	events := []struct {
		Time       string
		Event      string
		Path       string
		Process    string
		Suspicious bool
	}{
		{"12:34:56", "WRITE", "/var/log/auth.log", "rsyslog", false},
		{"12:34:57", "READ", "/etc/passwd", "nc", true},
		{"12:34:58", "CREATE", "/tmp/payload.sh", "bash", true},
		{"12:34:59", "DELETE", "/tmp/old_file", "cleanup", false},
		{"12:35:00", "MODIFY", "/etc/shadow", "unknown", true},
		{"12:35:01", "WRITE", "/root/.ssh/authorized_keys", "sshd", true},
		{"12:35:02", "READ", "/etc/sudoers", "sudo", false},
	}

	maxRows := height - 6
	start := t.scrollOffset
	end := start + maxRows
	if end > len(events) {
		end = len(events)
	}

	for i := start; i < end; i++ {
		e := events[i]
		line := fmt.Sprintf("%-8s %-8s %-35s %-15s", e.Time, e.Event, e.Path, e.Process)
		if e.Suspicious {
			line = suspiciousStyle.Render(line + " ⚠")
		}
		content.WriteString(line + "\n")
	}

	return content.String()
}

type AlertTab struct {
	scrollOffset int
	selectedIdx  int
	showDetail   bool
	alerts       []core.Alert
	dirty        bool
}

func (t *AlertTab) Update(data interface{}) tea.Cmd {
	t.dirty = true
	if ad, ok := data.(*AlertData); ok {
		t.alerts = ad.Recent
	}
	return nil
}
func (t *AlertTab) IsDirty() bool       { return t.dirty }
func (t *AlertTab) SetDirty(dirty bool) { t.dirty = dirty }

func (t *AlertTab) HandleKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		if t.scrollOffset > 0 {
			t.scrollOffset--
		}
	case "down", "j":
		if t.scrollOffset < len(t.alerts)-1 {
			t.scrollOffset++
		}
	case "enter":
		t.showDetail = !t.showDetail
	case "escape":
		t.showDetail = false
	}
	return nil
}

func (t *AlertTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	highStyle := lipgloss.NewStyle().Foreground(theme.Error).Bold(true)
	medStyle := lipgloss.NewStyle().Foreground(theme.Warning)
	lowStyle := lipgloss.NewStyle().Foreground(theme.Success)
	detailStyle := lipgloss.NewStyle().Foreground(theme.Muted)

	content.WriteString(headerStyle.Render("SECURITY ALERTS"))
	content.WriteString(" [Enter]Details [↑↓]Navigate\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	headerFmt := "%-8s %-8s %-30s %-20s"
	content.WriteString(headerStyle.Render(fmt.Sprintf(headerFmt, "TIME", "LEVEL", "TITLE", "RULE")))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n")

	alerts := []core.Alert{
		{ID: "1", Timestamp: time.Now(), Severity: "HIGH", Title: "Suspicious process detected", Description: "Process nc spawned with network capabilities", RuleName: "process-anomaly", Process: &core.ProcessInfo{PID: 5678, Name: "nc", Cmdline: "nc -l 4444 -e /bin/sh"}},
		{ID: "2", Timestamp: time.Now().Add(-time.Minute), Severity: "HIGH", Title: "Privilege escalation attempt", Description: "Process attempting to modify /etc/shadow", RuleName: "privilege-monitor", Process: &core.ProcessInfo{PID: 9999, Name: "unknown"}},
		{ID: "3", Timestamp: time.Now().Add(-2 * time.Minute), Severity: "MEDIUM", Title: "Unusual network connection", Description: "Connection to known malicious IP 192.168.1.100:4444", RuleName: "network-baseline", Network: &core.NetworkInfo{LocalAddr: "127.0.0.1", LocalPort: 8080, RemoteAddr: "192.168.1.100", RemotePort: 4444, PID: 5678}},
		{ID: "4", Timestamp: time.Now().Add(-3 * time.Minute), Severity: "MEDIUM", Title: "Suspicious file modification", Description: "File /etc/passwd was modified", RuleName: "file-watch", File: &core.FileInfo{Path: "/etc/passwd", Event: "MODIFY", PID: 1234}},
		{ID: "5", Timestamp: time.Now().Add(-5 * time.Minute), Severity: "LOW", Title: "Config file accessed", Description: "Configuration file /etc/hosts accessed", RuleName: "file-watch"},
	}

	t.alerts = alerts
	maxRows := height - 12
	start := t.scrollOffset
	if start >= len(alerts) {
		start = 0
	}
	end := start + maxRows
	if end > len(alerts) {
		end = len(alerts)
	}

	for i := start; i < end; i++ {
		a := alerts[i]
		timeStr := a.Timestamp.Format("15:04:05")

		style := lowStyle
		icon := "•"
		switch a.Severity {
		case "HIGH":
			style = highStyle
			icon = "⚠"
		case "MEDIUM":
			style = medStyle
			icon = "◐"
		}

		desc := a.Title
		if len(desc) > 28 {
			desc = desc[:28] + "..."
		}
		line := fmt.Sprintf("%-8s %-8s %-30s %-20s", timeStr, icon+" "+a.Severity, desc, a.RuleName)
		line = style.Render(line)
		content.WriteString(line + "\n")
	}

	if t.showDetail && len(alerts) > 0 && t.selectedIdx < len(alerts) {
		a := alerts[t.selectedIdx]
		content.WriteString("\n" + headerStyle.Render("ALERT DETAILS"))
		content.WriteString("\n" + strings.Repeat("─", width-4) + "\n")

		severityStyle := highStyle
		if a.Severity == "MEDIUM" {
			severityStyle = medStyle
		}
		if a.Severity == "LOW" {
			severityStyle = lowStyle
		}
		content.WriteString(fmt.Sprintf("  %s\n", severityStyle.Render(fmt.Sprintf("  Severity:    %s", a.Severity))))
		content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Title:       %s", a.Title))))
		content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Description: %s", a.Description))))
		content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Rule:        %s", a.RuleName))))
		content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Timestamp:   %s", a.Timestamp.Format(time.RFC3339)))))
		content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Alert ID:    %s", a.ID))))

		if a.Process != nil {
			content.WriteString("\n" + headerStyle.Render("RELATED PROCESS"))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  PID:         %d", a.Process.PID))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Name:        %s", a.Process.Name))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Command:     %s", a.Process.Cmdline))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  PPID:        %d", a.Process.PPID))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Status:      %s", a.Process.Status))))
			if a.Process.Memory > 0 {
				content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Memory:      %d bytes", a.Process.Memory))))
			}
		}

		if a.Network != nil {
			content.WriteString("\n" + headerStyle.Render("RELATED NETWORK"))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Local:       %s:%d", a.Network.LocalAddr, a.Network.LocalPort))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Remote:      %s:%d", a.Network.RemoteAddr, a.Network.RemotePort))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Protocol:    %s", a.Network.Protocol))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  State:       %s", a.Network.State))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  PID:         %d", a.Network.PID))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Process:     %s", a.Network.ProcessName))))
		}

		if a.File != nil {
			content.WriteString("\n" + headerStyle.Render("RELATED FILE"))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Path:        %s", a.File.Path))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Event:       %s", a.File.Event))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  PID:         %d", a.File.PID))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Process:     %s", a.File.Process))))
			content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Size:        %d bytes", a.File.Size))))
			if a.File.Entropy > 0 {
				content.WriteString(fmt.Sprintf("  %s\n", detailStyle.Render(fmt.Sprintf("  Entropy:     %.2f", a.File.Entropy))))
			}
		}

		content.WriteString(fmt.Sprintf("\n  %s\n", detailStyle.Render("  [Escape] Close")))
	}

	if len(alerts) > maxRows {
		content.WriteString(fmt.Sprintf("\nShowing %d-%d/%d | [Enter] Toggle details", start+1, end, len(alerts)))
	}

	return content.String()
}

type SystemTab struct {
	scrollOffset int
	dirty        bool
}

func (t *SystemTab) Update(data interface{}) tea.Cmd { t.dirty = true; return nil }
func (t *SystemTab) IsDirty() bool                   { return t.dirty }
func (t *SystemTab) SetDirty(dirty bool)             { t.dirty = dirty }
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

func (t *SystemTab) View(width, height int, theme *Theme) string {
	var content strings.Builder

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.Primary)
	metricStyle := lipgloss.NewStyle().Foreground(theme.Text)

	content.WriteString(headerStyle.Render("SYSTEM STATUS"))
	content.WriteString("\n")
	content.WriteString(strings.Repeat("─", width-4) + "\n\n")

	content.WriteString(fmt.Sprintf("%s\n", sectionStyle.Render("SYSTEM METRICS")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Uptime:          2d 14h 32m")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Load:            0.45, 0.32, 0.28")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Memory:          4.2GB / 6.4GB (65%%)")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Disk:            180GB / 400GB (45%%)")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  CPU Temp:        45°C")))

	content.WriteString(fmt.Sprintf("\n%s\n", sectionStyle.Render("GHOSTLINE STATUS")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Monitoring:      Active")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Rules Loaded:    12")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Decoys Active:   3")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Last Scan:       2 min ago")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  Database Size:   2.4MB")))

	content.WriteString(fmt.Sprintf("\n%s\n", sectionStyle.Render("QUICK COMMANDS")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  [1] Dashboard    [4] File Monitor")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  [2] Processes    [5] Alerts")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  [3] Network      [6] System")))
	content.WriteString(fmt.Sprintf("  %s\n", metricStyle.Render("  [r] Refresh      [q] Quit")))

	return content.String()
}
