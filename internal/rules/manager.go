package rules

import (
	"fmt"
	"os"
)

// Manager handles rule management operations
type Manager struct {
	_ []RuleInfo // unused field kept for future use
}

// RuleInfo contains metadata about a detection rule
type RuleInfo struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Severity    string `yaml:"severity"`
	Type        string `yaml:"type"`
	FilePath    string `yaml:"file_path"`
	Enabled     bool   `yaml:"enabled"`
}

// NewManager creates a new rule manager
func NewManager() *Manager {
	return &Manager{}
}

// ListRules returns all available rules
func (m *Manager) ListRules() []RuleInfo {
	// TODO: Implement rule discovery from filesystem
	return []RuleInfo{
		{
			Name:        "process-anomaly",
			Description: "Detects suspicious process behavior",
			Severity:    "high",
			Type:        "process",
			FilePath:    "/etc/ghostline/rules/process-anomaly.yaml",
			Enabled:     true,
		},
		{
			Name:        "network-baseline",
			Description: "Monitors network connection patterns",
			Severity:    "medium",
			Type:        "network",
			FilePath:    "/etc/ghostline/rules/network-baseline.yaml",
			Enabled:     true,
		},
	}
}

// Format returns a formatted string representation of the rule
func (r RuleInfo) Format() string {
	status := "✅"
	if !r.Enabled {
		status = "❌"
	}
	return fmt.Sprintf("%s [%s] %s - %s (%s)",
		status, r.Severity, r.Name, r.Description, r.Type)
}

// Validator validates rule files
type Validator struct{}

// NewValidator creates a new rule validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateFile validates a rule file
func (v *Validator) ValidateFile(filePath string) error {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("rule file does not exist: %s", filePath)
	}

	// TODO: Implement YAML/TOML validation
	// This would parse the file and validate:
	// - Required fields are present
	// - Field types are correct
	// - Rule logic is valid
	// - No syntax errors

	return nil // Valid for now
}

// Generator generates rule templates
type Generator struct{}

// NewGenerator creates a new rule generator
func NewGenerator() *Generator {
	return &Generator{}
}

// GenerateTemplate generates a rule template of the specified type
func (g *Generator) GenerateTemplate(templateType string) (string, error) {
	switch templateType {
	case "basic":
		return g.generateBasicTemplate(), nil
	case "process":
		return g.generateProcessTemplate(), nil
	case "network":
		return g.generateNetworkTemplate(), nil
	case "file":
		return g.generateFileTemplate(), nil
	default:
		return "", fmt.Errorf("unsupported template type: %s", templateType)
	}
}

func (g *Generator) generateBasicTemplate() string {
	return `# Basic Ghostline Detection Rule
name: "example-rule"
description: "Example detection rule"
severity: "medium"
type: "process"

conditions:
  - field: "name"
    operator: "equals"
    value: "suspicious_binary"
  - field: "cpu_percent"
    operator: "greater_than"
    value: 80.0

actions:
  - type: "alert"
    message: "Suspicious process detected"
  - type: "log"
    file: "/var/log/ghostline/alerts.log"
`
}

func (g *Generator) generateProcessTemplate() string {
	return `# Process Monitoring Rule
name: "process-monitor"
description: "Monitor process execution patterns"
severity: "high"
type: "process"

conditions:
  - field: "name"
    operator: "matches"
    value: ".*suspicious.*"
  - field: "parent_name"
    operator: "not_equals"
    value: "systemd"

actions:
  - type: "alert"
    severity: "high"
    message: "Suspicious process execution detected"
`
}

func (g *Generator) generateNetworkTemplate() string {
	return `# Network Connection Rule
name: "network-monitor"
description: "Monitor network connections"
severity: "medium"
type: "network"

conditions:
  - field: "remote_port"
    operator: "in"
    value: [22, 80, 443, 8080]
  - field: "state"
    operator: "equals"
    value: "ESTABLISHED"

actions:
  - type: "alert"
    message: "Network connection established"
`
}

func (g *Generator) generateFileTemplate() string {
	return `# File System Rule
name: "file-monitor"
description: "Monitor file system changes"
severity: "low"
type: "file"

conditions:
  - field: "path"
    operator: "starts_with"
    value: "/etc/"
  - field: "event"
    operator: "in"
    value: ["CREATE", "MODIFY", "DELETE"]

actions:
  - type: "log"
    message: "File system change detected"
`
}

// WriteToFile writes content to a file
func WriteToFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}
