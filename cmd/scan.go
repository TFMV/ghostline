package cmd

import (
	"fmt"
	"log"

	"github.com/TFMV/ghostline/internal/scanner"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan system for security issues",
	Long: `Perform security scans including:
- High-entropy binary detection
- Modified ELF header analysis  
- Unauthorized mount detection
- FIFO injection scanning`,
	Run: runScan,
}

var (
	scanPath      string
	scanType      string
	scanRecursive bool
	scanOutput    string
	scanThreshold float64
)

func init() {
	scanCmd.Flags().StringVarP(&scanPath, "path", "p", "/", "path to scan")
	scanCmd.Flags().StringVarP(&scanType, "type", "t", "all", "scan type (entropy, elf, mounts, fifo, all)")
	scanCmd.Flags().BoolVarP(&scanRecursive, "recursive", "r", true, "recursive scanning")
	scanCmd.Flags().StringVarP(&scanOutput, "output", "o", "", "output file")
	scanCmd.Flags().Float64Var(&scanThreshold, "threshold", 7.5, "entropy threshold for binary detection")
}

func runScan(cmd *cobra.Command, args []string) {
	if len(args) > 0 {
		scanPath = args[0]
	}

	s := scanner.NewScanner()
	config := scanner.ScanConfig{
		Path:             scanPath,
		Type:             scanType,
		Recursive:        scanRecursive,
		EntropyThreshold: scanThreshold,
	}

	fmt.Printf("Starting security scan...\n")
	fmt.Printf("Path: %s\n", scanPath)
	fmt.Printf("Type: %s\n", scanType)
	if scanRecursive {
		fmt.Printf("Recursive: enabled\n")
	}
	fmt.Printf("\n")

	results, err := s.Scan(config)
	if err != nil {
		log.Fatalf("Scan failed: %v", err)
	}

	// Display results
	fmt.Printf("📊 Scan Results:\n")
	fmt.Printf("=================\n\n")

	if len(results.HighEntropyFiles) > 0 {
		fmt.Printf("High Entropy Binaries (%d):\n", len(results.HighEntropyFiles))
		for _, file := range results.HighEntropyFiles {
			fmt.Printf("   %s (entropy: %.2f)\n", file.Path, file.Entropy)
		}
		fmt.Printf("\n")
	}

	if len(results.ModifiedELFs) > 0 {
		fmt.Printf("Modified ELF Headers (%d):\n", len(results.ModifiedELFs))
		for _, elf := range results.ModifiedELFs {
			fmt.Printf("   %s: %s\n", elf.Path, elf.Modification)
		}
		fmt.Printf("\n")
	}

	if len(results.SuspiciousMounts) > 0 {
		fmt.Printf("Suspicious Mounts (%d):\n", len(results.SuspiciousMounts))
		for _, mount := range results.SuspiciousMounts {
			fmt.Printf("   %s -> %s (%s)\n", mount.Device, mount.Path, mount.Type)
		}
		fmt.Printf("\n")
	}

	if len(results.FIFOInjections) > 0 {
		fmt.Printf("FIFO Injections (%d):\n", len(results.FIFOInjections))
		for _, fifo := range results.FIFOInjections {
			fmt.Printf("   %s (PID: %d)\n", fifo.Path, fifo.PID)
		}
		fmt.Printf("\n")
	}

	// Summary
	totalIssues := len(results.HighEntropyFiles) + len(results.ModifiedELFs) +
		len(results.SuspiciousMounts) + len(results.FIFOInjections)

	if totalIssues == 0 {
		fmt.Printf("✅ No security issues detected\n")
	} else {
		fmt.Printf("Total issues found: %d\n", totalIssues)
	}

	// Save to file if requested
	if scanOutput != "" {
		if err := s.SaveResults(scanOutput, results); err != nil {
			log.Printf("Failed to save results: %v", err)
		} else {
			fmt.Printf("Results saved to: %s\n", scanOutput)
		}
	}
}
