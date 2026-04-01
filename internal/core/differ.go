package core

import (
	"encoding/json"
	"fmt"
	"os"
)

// Differ compares system snapshots
type Differ struct{}

// NewDiffer creates a new snapshot differ
func NewDiffer() *Differ {
	return &Differ{}
}

// CompareSnapshots compares two system snapshots
func (d *Differ) CompareSnapshots(from, to string) (*DiffResult, error) {
	fromSnap, err := d.loadSnapshot(from)
	if err != nil {
		return nil, fmt.Errorf("failed to load from snapshot: %w", err)
	}

	toSnap, err := d.loadSnapshot(to)
	if err != nil {
		return nil, fmt.Errorf("failed to load to snapshot: %w", err)
	}

	result := &DiffResult{
		From:    from,
		To:      to,
		Summary: DiffSummary{},
	}

	byPIDFrom := make(map[int]ProcessInfo)
	for _, p := range fromSnap.Processes {
		byPIDFrom[p.PID] = p
	}
	byPIDTo := make(map[int]ProcessInfo)
	for _, p := range toSnap.Processes {
		byPIDTo[p.PID] = p
	}

	for pid, fromProc := range byPIDFrom {
		if toProc, exists := byPIDTo[pid]; exists {
			changes := d.compareProcess(fromProc, toProc)
			if len(changes) > 0 {
				result.ProcessChanges = append(result.ProcessChanges, ProcessDiff{
					Type:    "modified",
					PID:     pid,
					Before:  &fromProc,
					After:   &toProc,
					Changes: changes,
				})
				result.Summary.ProcessesChanged++
			}
		} else {
			result.ProcessChanges = append(result.ProcessChanges, ProcessDiff{
				Type:   "removed",
				PID:    pid,
				Before: &fromProc,
			})
			result.Summary.ProcessesRemoved++
		}
	}

	for pid, toProc := range byPIDTo {
		if _, exists := byPIDFrom[pid]; !exists {
			result.ProcessChanges = append(result.ProcessChanges, ProcessDiff{
				Type:  "added",
				PID:   pid,
				After: &toProc,
			})
			result.Summary.ProcessesAdded++
		}
	}

	byNetKey := make(map[string]NetworkInfo)
	for _, n := range fromSnap.Network {
		byNetKey[d.netKey(n)] = n
	}
	toNetKey := make(map[string]NetworkInfo)
	for _, n := range toSnap.Network {
		toNetKey[d.netKey(n)] = n
	}

	for key, fromNet := range byNetKey {
		if toNet, exists := toNetKey[key]; exists {
			result.NetworkChanges = append(result.NetworkChanges, NetworkDiff{
				Type:   "modified",
				Before: &fromNet,
				After:  &toNet,
			})
		} else {
			result.NetworkChanges = append(result.NetworkChanges, NetworkDiff{
				Type:   "removed",
				Before: &fromNet,
			})
			result.Summary.NetworkRemoved++
		}
	}

	for key, toNet := range toNetKey {
		if _, exists := byNetKey[key]; !exists {
			result.NetworkChanges = append(result.NetworkChanges, NetworkDiff{
				Type:  "added",
				After: &toNet,
			})
			result.Summary.NetworkAdded++
		}
	}

	result.Summary.TotalChanges = result.Summary.ProcessesAdded + result.Summary.ProcessesRemoved +
		result.Summary.ProcessesChanged + result.Summary.NetworkAdded + result.Summary.NetworkRemoved +
		result.Summary.FilesChanged

	return result, nil
}

func (d *Differ) netKey(n NetworkInfo) string {
	return fmt.Sprintf("%s:%d-%s:%d", n.LocalAddr, n.LocalPort, n.RemoteAddr, n.RemotePort)
}

func (d *Differ) loadSnapshot(path string) (*SystemSnapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var snap SystemSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("failed to parse snapshot: %w", err)
	}

	return &snap, nil
}

func (d *Differ) compareProcess(from, to ProcessInfo) []string {
	var changes []string
	if from.Name != to.Name {
		changes = append(changes, fmt.Sprintf("name: %s -> %s", from.Name, to.Name))
	}
	if from.Status != to.Status {
		changes = append(changes, fmt.Sprintf("status: %s -> %s", from.Status, to.Status))
	}
	if from.CPU != to.CPU {
		changes = append(changes, fmt.Sprintf("cpu: %.2f -> %.2f", from.CPU, to.CPU))
	}
	if from.Memory != to.Memory {
		changes = append(changes, fmt.Sprintf("memory: %d -> %d", from.Memory, to.Memory))
	}
	return changes
}

// DiffRenderer renders diff results in various formats
type DiffRenderer struct {
	format string
}

// NewDiffRenderer creates a new diff renderer
func NewDiffRenderer(format string) *DiffRenderer {
	return &DiffRenderer{format: format}
}

// Render renders the diff result in the specified format
func (dr *DiffRenderer) Render(result *DiffResult) (string, error) {
	switch dr.format {
	case "table":
		return dr.renderTable(result)
	case "json":
		return dr.renderJSON(result)
	case "html":
		return dr.renderHTML(result)
	default:
		return "", fmt.Errorf("unsupported format: %s", dr.format)
	}
}

func (dr *DiffRenderer) renderTable(result *DiffResult) (string, error) {
	output := fmt.Sprintf("Snapshot Comparison: %s -> %s\n", result.From, result.To)
	output += "=" + fmt.Sprintf("%*s", len(output)-1, "") + "\n\n"

	output += "Summary:\n"
	output += fmt.Sprintf("  Processes Added:   %d\n", result.Summary.ProcessesAdded)
	output += fmt.Sprintf("  Processes Removed: %d\n", result.Summary.ProcessesRemoved)
	output += fmt.Sprintf("  Processes Changed: %d\n", result.Summary.ProcessesChanged)
	output += fmt.Sprintf("  Network Added:     %d\n", result.Summary.NetworkAdded)
	output += fmt.Sprintf("  Network Removed:   %d\n", result.Summary.NetworkRemoved)
	output += fmt.Sprintf("  Files Changed:     %d\n", result.Summary.FilesChanged)
	output += fmt.Sprintf("  Total Changes:     %d\n", result.Summary.TotalChanges)

	return output, nil
}

func (dr *DiffRenderer) renderJSON(result *DiffResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal diff: %w", err)
	}
	return string(data), nil
}

func (dr *DiffRenderer) renderHTML(result *DiffResult) (string, error) {
	// TODO: Implement HTML rendering
	return "<html><body>HTML rendering not yet implemented</body></html>", nil
}
