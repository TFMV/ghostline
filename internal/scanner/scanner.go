package scanner

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TFMV/ghostline/internal/core"
)

// Scanner performs security scans on the system
type Scanner struct{}

// ScanConfig defines configuration for security scanning
type ScanConfig struct {
	Path             string
	Type             string
	Recursive        bool
	EntropyThreshold float64
}

// NewScanner creates a new security scanner
func NewScanner() *Scanner {
	return &Scanner{}
}

// Scan performs a security scan based on the configuration
func (s *Scanner) Scan(config ScanConfig) (*core.ScanResults, error) {
	results := &core.ScanResults{
		Timestamp: time.Now(),
		ScanPath:  config.Path,
	}

	switch config.Type {
	case "entropy":
		return s.scanEntropy(config, results)
	case "elf":
		return s.scanELF(config, results)
	case "mounts":
		return s.scanMounts(config, results)
	case "fifo":
		return s.scanFIFO(config, results)
	case "all":
		return s.scanAll(config, results)
	default:
		return nil, fmt.Errorf("unsupported scan type: %s", config.Type)
	}
}

// scanAll performs all types of security scans
func (s *Scanner) scanAll(config ScanConfig, results *core.ScanResults) (*core.ScanResults, error) {
	log.Printf("Performing comprehensive security scan on: %s", config.Path)

	// Scan for high entropy files
	if _, err := s.scanEntropy(config, results); err != nil {
		log.Printf("Entropy scan failed: %v", err)
	}

	// Scan for modified ELF files
	if _, err := s.scanELF(config, results); err != nil {
		log.Printf("ELF scan failed: %v", err)
	}

	// Scan for suspicious mounts
	if _, err := s.scanMounts(config, results); err != nil {
		log.Printf("Mount scan failed: %v", err)
	}

	// Scan for FIFO injections
	if _, err := s.scanFIFO(config, results); err != nil {
		log.Printf("FIFO scan failed: %v", err)
	}

	return results, nil
}

// scanEntropy scans for high-entropy binary files
func (s *Scanner) scanEntropy(config ScanConfig, results *core.ScanResults) (*core.ScanResults, error) {
	log.Printf("Scanning for high-entropy binaries in: %s", config.Path)

	err := filepath.Walk(config.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continue on errors
		}

		// Skip directories
		if info.IsDir() {
			if !config.Recursive && path != config.Path {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip small files
		if info.Size() < 1024 {
			return nil
		}

		// Check if file is executable
		if info.Mode()&0111 == 0 {
			return nil
		}

		entropy, err := s.calculateEntropy(path)
		if err != nil {
			return nil
		}

		if entropy > config.EntropyThreshold {
			results.HighEntropyFiles = append(results.HighEntropyFiles, core.EntropyFile{
				Path:    path,
				Entropy: entropy,
				Size:    info.Size(),
			})
		}

		return nil
	})

	return results, err
}

// scanELF scans for modified ELF headers
func (s *Scanner) scanELF(config ScanConfig, results *core.ScanResults) (*core.ScanResults, error) {
	log.Printf("Scanning for modified ELF headers in: %s", config.Path)

	err := filepath.Walk(config.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			if !config.Recursive && path != config.Path {
				return filepath.SkipDir
			}
			return nil
		}

		// Check if file is an ELF binary
		if !s.isELFFile(path) {
			return nil
		}

		// Check for modifications
		if modification := s.checkELFModification(path); modification != "" {
			results.ModifiedELFs = append(results.ModifiedELFs, core.ELFFile{
				Path:         path,
				Modification: modification,
			})
		}

		return nil
	})

	return results, err
}

// scanMounts scans for suspicious filesystem mounts
func (s *Scanner) scanMounts(config ScanConfig, results *core.ScanResults) (*core.ScanResults, error) {
	log.Printf("Scanning for suspicious mounts")

	// Read /proc/mounts
	mountsFile := "/proc/mounts"
	file, err := os.Open(mountsFile)
	if err != nil {
		return results, fmt.Errorf("failed to open %s: %w", mountsFile, err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return results, fmt.Errorf("failed to read %s: %w", mountsFile, err)
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]
		fsType := fields[2]
		options := strings.Split(fields[3], ",")

		// Check for suspicious mounts
		if s.isSuspiciousMount(device, mountPoint, fsType, options) {
			results.SuspiciousMounts = append(results.SuspiciousMounts, core.MountInfo{
				Device:     device,
				Path:       mountPoint,
				Type:       fsType,
				Options:    options,
				Suspicious: true,
			})
		}
	}

	return results, nil
}

// scanFIFO scans for FIFO injection attacks
func (s *Scanner) scanFIFO(config ScanConfig, results *core.ScanResults) (*core.ScanResults, error) {
	log.Printf("Scanning for FIFO injections")

	// TODO: Implement FIFO injection detection
	// This would involve:
	// 1. Finding FIFO files in suspicious locations
	// 2. Checking for processes with unusual FIFO usage
	// 3. Detecting FIFO-based privilege escalation attempts

	return results, nil
}

// calculateEntropy calculates the Shannon entropy of a file
func (s *Scanner) calculateEntropy(filePath string) (float64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	// Read first 8KB for entropy calculation
	buffer := make([]byte, 8192)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return 0, err
	}

	if n == 0 {
		return 0, nil
	}

	// Count byte frequencies
	freq := make(map[byte]int)
	for i := 0; i < n; i++ {
		freq[buffer[i]]++
	}

	// Calculate Shannon entropy
	entropy := 0.0
	for _, count := range freq {
		p := float64(count) / float64(n)
		if p > 0 {
			entropy -= p * math.Log2(p)
		}
	}

	return entropy, nil
}

// isELFFile checks if a file is an ELF binary
func (s *Scanner) isELFFile(filePath string) bool {
	file, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer file.Close()

	// Read ELF magic bytes
	magic := make([]byte, 4)
	n, err := file.Read(magic)
	if err != nil || n != 4 {
		return false
	}

	// Check for ELF magic: 0x7F, 'E', 'L', 'F'
	return magic[0] == 0x7F && magic[1] == 'E' && magic[2] == 'L' && magic[3] == 'F'
}

// checkELFModification checks if an ELF file has suspicious modifications
func (s *Scanner) checkELFModification(filePath string) string {
	// TODO: Implement ELF header analysis
	// This would check for:
	// - Modified entry points
	// - Unusual section headers
	// - Injected code sections
	// - Abnormal program headers

	return "" // No modifications detected for now
}

// isSuspiciousMount checks if a mount is suspicious
func (s *Scanner) isSuspiciousMount(device, mountPoint, fsType string, options []string) bool {
	// Check for suspicious filesystem types
	suspiciousFS := []string{"debugfs", "tracefs"}
	for _, suspicious := range suspiciousFS {
		if fsType == suspicious {
			return true
		}
	}

	// Check for world-writable mounts in sensitive locations
	if strings.HasPrefix(mountPoint, "/etc") || strings.HasPrefix(mountPoint, "/usr") {
		for _, option := range options {
			if option == "rw" {
				return true
			}
		}
	}

	// Check for tmpfs mounts in unusual locations
	if fsType == "tmpfs" && !strings.HasPrefix(mountPoint, "/tmp") &&
		!strings.HasPrefix(mountPoint, "/dev") && !strings.HasPrefix(mountPoint, "/run") {
		return true
	}

	return false
}

// SaveResults saves scan results to a file
func (s *Scanner) SaveResults(filePath string, results *core.ScanResults) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create results file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return fmt.Errorf("failed to encode results: %w", err)
	}

	return nil
}
