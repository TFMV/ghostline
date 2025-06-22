Ghostline
Zero-cloud, counterintelligence-grade local observability.Built in Go for developers, red-teamers, and security professionals who demand real-time, local-first threat tracing without cloud dependencies.

🧭 Mission
Ghostline provides local-first observability and threat tracing for those who prioritize security and distrust cloud-based dashboards. It delivers raw, actionable insights into system activity—processes, networks, and files—directly on your machine, with no outbound telemetry.

⚙️ Key Features



Feature
Description



Process Tree Shadowing
Tracks process lifecycles, privilege escalations, and hidden PIDs.


Network Footprinting
Monitors all sockets (AF_INET, UNIX, raw) for listeners and anomalies.


Filesystem Drift Tracking
Detects unauthorized binaries, modified ELF headers, and mounts.


Behavioral Correlation
Synchronizes procfs, syscalls, and network signals into coherent timelines.


Flight Recorder Mode
Captures and replays system state for forensic analysis.


Zero-Cloud Telemetry
Fully local analysis, airgap-compatible, no external connections.


Portable Audit Rules
YAML/TOML-based rules for custom detection logic.


Built-in Decoys
Honeypots to trap and detect malicious activity.



🧪 Architecture

Core: Go-based engine for syscall tracing, procfs parsing, and socket inspection.
Optional eBPF: Deep syscall and netlink tracing (opt-in for advanced users).
Interfaces:
TUI: Terminal-based dashboard for real-time monitoring.
CLI: Scriptable commands for automation.
Static Reports: Lightweight HTML reports (no JavaScript).


Storage: BoltDB for efficient snapshot storage.
Extensibility: Go plugin API for custom detection modules.


🎯 Use Cases

Red-Team Recon: Simulate attacks to test detection capabilities.
Developer Debugging: Audit tool behavior and system interactions.
Endpoint Hardening: Baseline and monitor for configuration drift.
Forensic Analysis: Replay system state to investigate incidents.


🚀 Quick Start
Installation
git clone https://github.com/TFMV/ghostline
cd ghostline
go build -o ghostline
go mod tidy

Basic Commands
# Start real-time monitoring with a rule
./ghostline watch --rule ./rules/suspicious-process.yaml

# Record system activity for 5 minutes
./ghostline record --duration 5m --output /tmp/audit.db

# Compare snapshots
./ghostline diff --from snapshot-old.db --to snapshot-new.db

# Trace a process
./ghostline trace --pid 1234 --tree

# Launch TUI dashboard
./ghostline dashboard

# Deploy an SSH honeypot
./ghostline decoy deploy ssh --port 2222


📋 Command Reference
record
Capture system state for analysis.
ghostline record --duration <time> --output <file> [--pid <id>] [--rules <files>]
  --duration    Recording duration (e.g., "5m", default: 5m)
  --output      Output database file
  --pid         Focus on specific process tree
  --rules       Apply rule files during recording

diff
Compare two system snapshots.
ghostline diff --from <file> --to <file> [--format <table|json|html>] [--output <file>]
  --from        Source snapshot file
  --to          Target snapshot file
  --format      Output format (default: table)
  --output      Output file (default: stdout)

watch
Monitor system in real-time with rules.
ghostline watch --rule <files> [--output <file>] [--interval <time>] [--quiet]
  --rule        Rule files to apply
  --output      Log alerts to file
  --interval    Monitoring interval (default: 1s)
  --quiet       Suppress non-alert output

trace
Trace process execution and syscalls.
ghostline trace --pid <id> [--tree] [--syscalls] [--depth <n>] [--follow]
  --pid         Process ID to trace
  --tree        Show process tree
  --syscalls    Trace system calls
  --depth       Max tree depth (default: unlimited)
  --follow      Follow child processes

replay
Replay recorded system activity.
ghostline replay --file <file> [--start <time>] [--end <time>] [--speed <n>] [--filter <expr>]
  --file        Snapshot file
  --start       Start time (RFC3339 or relative)
  --end         End time (RFC3339 or relative)
  --speed       Playback speed (default: 1.0)
  --filter      Event filter expression

dashboard
Launch interactive TUI dashboard.
ghostline dashboard [--refresh <time>] [--theme <dark|light>]
  --refresh     Refresh interval (default: 1s)
  --theme       UI theme (default: dark)

scan
Run security scans on files or paths.
ghostline scan --path <path> --type <entropy|elf|mounts|fifo|all> [--recursive] [--threshold <n>] [--output <file>]
  --path        Path to scan (default: /)
  --type        Scan type (default: all)
  --recursive   Scan recursively (default: true)
  --threshold   Entropy threshold (default: 7.5)
  --output      Output file

decoy
Manage honeypot processes.
ghostline decoy deploy <ssh|http|ftp|process> [--port <n>] [--profile <name>] [--count <n>]
  --port        Port for network decoys
  --profile     Decoy profile (default: default)
  --count       Number of decoys (default: 1)

ghostline decoy list
ghostline decoy stop <id>

rules
Manage detection rules.
ghostline rules validate <file...>
ghostline rules list
ghostline rules create [--output <file>] [--template <basic|network|process|file>]
  --output      Output file for new rule
  --template    Rule template (default: basic)


📝 Detection Rules
Define custom monitoring logic in YAML:
name: suspicious-process
description: Detects high-CPU processes with suspicious names
severity: high
type: process
conditions:
  - field: name
    operator: matches
    value: .*(nc|netcat|ncat).*
  - field: cpu_percent
    operator: greater_than
    value: 80.0
actions:
  - type: alert
    severity: high
    message: Suspicious process detected
  - type: log
    file: /var/log/ghostline/alerts.log

Rule Types:

Process: Monitor process behavior.
Network: Track connections and traffic.
File: Detect filesystem changes.
Behavioral: Identify complex attack patterns.


🕳️ Decoy System
Deploy honeypots to detect attackers:
# SSH honeypot on port 2222
ghostline decoy deploy ssh --port 2222

# HTTP honeypot
ghostline decoy deploy http --port 8080

# Process-based decoy
ghostline decoy deploy process --profile vulnerable-service


🎛️ TUI Dashboard
Real-time monitoring interface with:

Processes: Live process tree and resource usage.
Network: Active connections and listeners.
Files: Filesystem activity.
Alerts: Rule-based alerts.

Controls:

Tab / Shift+Tab: Switch tabs.
Q / Ctrl+C: Exit.
Auto-refresh: 1s default.


🔐 Design Principles

Verify Everything: Assumes compromise, builds a local observability perimeter.
Audit Always: Observability is non-negotiable for security.
Simplicity: Auditable codebase, minimal dependencies, small binaries.
Zero-Cloud: Local processing, no telemetry, airgap-ready.


🛠️ Development
Project Structure
ghostline/
├── cmd/                    # CLI commands
├── internal/
│   ├── core/               # Monitoring engines
│   ├── tui/                # TUI implementation
│   ├── rules/              # Rule system
│   ├── decoy/              # Honeypot system
│   ├── scanner/            # Security scanner
├── rules/                  # Default rule library
└── docs/                   # Documentation

Building
# Build binary
go build -o ghostline

# Run tests
go test ./...

# Cross-platform builds
GOOS=linux GOARCH=amd64 go build -o ghostline-linux
GOOS=darwin GOARCH=amd64 go build -o ghostline-darwin

Contributing

Fork the repo.
Create a feature branch.
Add tests for new features.
Run go test ./....
Submit a pull request.


📊 Performance

Memory: ~10MB baseline, scales with processes.
CPU: <5% on modern systems.
Storage: ~1MB/hour for typical activity.
Network: Zero outbound traffic.


🤝 Inspirations

Tailscale netstack: Clean network stack design.
strace, lsof, auditd, falco: System observability pioneers.
Plan 9: Simplicity through file-like interfaces.
Field Notebooks: Reliable, low-tech logging.


📄 License
MIT License - see LICENSE.

⚠️ Disclaimer
Ghostline is for legitimate security research, system administration, and defensive use. Users must comply with applicable laws. The authors are not liable for misuse.
