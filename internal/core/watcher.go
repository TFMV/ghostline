package core

import (
	"fmt"
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Watcher monitors system activity and triggers rule-based alerts
type Watcher struct {
	rules  []Rule
	active bool
}

// Rule represents a detection rule
type Rule struct {
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Severity    string                 `yaml:"severity"`
	Type        string                 `yaml:"type"` // process, network, file
	Conditions  map[string]interface{} `yaml:"conditions"`
}

// NewWatcher creates a new system watcher
func NewWatcher() *Watcher {
	return &Watcher{}
}

// LoadRules loads detection rules from files
func (w *Watcher) LoadRules(filePaths []string) error {
	for _, filePath := range filePaths {
		rules, err := w.loadRuleFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to load rule file %s: %w", filePath, err)
		}
		w.rules = append(w.rules, rules...)
	}
	return nil
}

// Start begins real-time monitoring
func (w *Watcher) Start(alerts chan<- Alert, interval string) error {
	if w.active {
		return fmt.Errorf("watcher is already active")
	}

	duration, err := time.ParseDuration(interval)
	if err != nil {
		return fmt.Errorf("invalid interval: %w", err)
	}

	w.active = true
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for w.active {
		<-ticker.C
		w.checkRules(alerts)
	}

	return nil
}

// Stop ends monitoring
func (w *Watcher) Stop() {
	w.active = false
}

// loadRuleFile loads rules from a single file
func (w *Watcher) loadRuleFile(filePath string) ([]Rule, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var rules []Rule
	if err := yaml.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	if len(rules) == 0 {
		log.Printf("No rules found in: %s", filePath)
		return []Rule{}, nil
	}

	log.Printf("Loaded %d rules from: %s", len(rules), filePath)
	return rules, nil
}

// checkRules evaluates all loaded rules against current system state
func (w *Watcher) checkRules(alerts chan<- Alert) {
	for _, rule := range w.rules {
		if violations := w.evaluateRule(rule); len(violations) > 0 {
			for _, violation := range violations {
				alert := Alert{
					ID:          fmt.Sprintf("alert_%d", time.Now().Unix()),
					Timestamp:   time.Now(),
					Severity:    rule.Severity,
					Title:       rule.Name,
					Description: rule.Description,
					RuleName:    rule.Name,
					Metadata:    violation,
				}

				select {
				case alerts <- alert:
				default:
					log.Printf("Alert channel full, dropping alert: %s", alert.Title)
				}
			}
		}
	}
}

// evaluateRule checks if a rule is violated by current system state
func (w *Watcher) evaluateRule(rule Rule) []map[string]interface{} {
	var violations []map[string]interface{}

	switch rule.Type {
	case "process":
		if name, ok := rule.Conditions["name"].(string); ok {
			if w.checkProcessCondition(name) {
				violations = append(violations, map[string]interface{}{
					"type":  "process",
					"name":  name,
					"match": true,
				})
			}
		}
	case "network":
		if port, ok := rule.Conditions["port"].(float64); ok {
			if w.checkNetworkCondition(int(port)) {
				violations = append(violations, map[string]interface{}{
					"type": "network",
					"port": int(port),
				})
			}
		}
	case "file":
		if path, ok := rule.Conditions["path"].(string); ok {
			if w.checkFileCondition(path) {
				violations = append(violations, map[string]interface{}{
					"type": "file",
					"path": path,
				})
			}
		}
	}

	return violations
}

func (w *Watcher) checkProcessCondition(name string) bool {
	_ = name
	return false
}

func (w *Watcher) checkNetworkCondition(port int) bool {
	_ = port
	return false
}

func (w *Watcher) checkFileCondition(path string) bool {
	_ = path
	return false
}
