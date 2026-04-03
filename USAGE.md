# Ghostline Usage Guide

## Commands

```bash
# Start the interactive dashboard
ghostline dashboard

# Run a security scan
ghostline scan --path /usr/bin

# Record system state
ghostline record --output session.ghost --duration 1h

# Replay a recording
ghostline replay --file session.ghost

# Compare two snapshots
ghostline diff --before state1.ghost --after state2.ghost

# Monitor specific process
ghostline watch --pid 1234

# Deploy honeypots
ghostline decoy deploy --type ssh,http --port 2222

# Manage detection rules
ghostline rules --file rules.yaml
```

## Dashboard

Launch with `ghostline dashboard`. Navigate using keyboard shortcuts.

### Navigation

| Key | Action |
|-----|--------|
| `1-6` | Jump to tab |
| `Tab` / `←` / `→` | Next/previous tab |
| `↑` / `↓` | Scroll |
| `r` | Force refresh |
| `q` / `Ctrl+C` | Quit |

### Tabs

**Overview** - System summary with suspicious counts and alerts by severity

**Processes** - List of running processes
- Press `s` to cycle sort (pid → name → cpu → memory)
- Press `a` to toggle ascending/descending
- Press `Enter` to view process details (PID, name, status, CPU%, memory)
- Suspicious processes marked with ⚠

**Network** - Active connections
- Press `f` to toggle filter (show all / established only)
- Press `Enter` to view connection details
- Suspicious connections (port 4444, etc.) marked with ⚠

**Files** - Recent filesystem events with suspicious file access marked ⚠

**Alerts** - Security alerts sorted by severity
- Press `Enter` to view full alert details including:
  - Severity, title, description, rule name, timestamp
  - Related process info (PID, name, command, PPID, status)
  - Related network connection (local/remote address, port, protocol)
  - Related file info (path, event, size, entropy)
- Press `Escape` to close details panel

**System** - System metrics and Ghostline status

### Interpreting Alerts

**HIGH severity** (⚠) - Immediate attention required
- Suspicious processes (reverse shells, nc listeners)
- Privilege escalation attempts
- Unauthorized file modifications

**MEDIUM severity** (◐) - Investigate
- Unusual network connections
- Suspicious file access

**LOW severity** (•) - Informational
- Configuration file access
- Normal system events