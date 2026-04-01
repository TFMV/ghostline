# Ghostline Performance Benchmark Report
Generated: 2026-03-31

## System Information
- Go Version: 1.24.4
- OS: darwin/arm64
- CPU Cores: 10

## Database Performance
| Metric | Value |
|--------|-------|
| Average Write Time | 8.02ms |
| Average Read Time | 2.54µs |
| Average Batch Time | 128.52µs |
| Average Bulk Write Time | 7.82ms |
| Average Iteration Time | 93.92µs |
| Throughput | 124,735 ops/sec |

## Monitor Performance
| Metric | Value |
|--------|-------|
| Average Process Scan Time | 5.49ms |
| Average Network Scan Time | 5.20ms |
| Average File Scan Time | 5.20ms |
| Processes Per Second | 182 |
| Connections Per Second | 192 |

## TUI Performance
| Metric | Value |
|--------|-------|
| Average Render Time | 3.41ms |
| Average Collection Time | 1.14ms |
| Average Cache Hit Rate | 80% |
| FPS | 293 |

## Memory Usage
| Metric | Value |
|--------|-------|
| Heap Allocated | 1 MB |
| Heap System | 10 MB |
| Heap In Use | 2 MB |
| Heap Idle | 8 MB |
| Heap Released | 5 MB |
| Heap Objects | 4,471 |
| Goroutines | 4 |

## Notes
- Benchmark run with 1,000 database operations, 50 monitor scans, and 50 TUI renders
- All operations complete in acceptable timeframes for real-time monitoring use cases
