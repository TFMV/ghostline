package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TFMV/ghostline/internal/core"
	"github.com/spf13/cobra"
)

var recordCmd = &cobra.Command{
	Use:   "record",
	Short: "Record system state for specified duration",
	Long: `Record comprehensive system state including:
- Process tree snapshots
- Network socket states  
- Filesystem changes
- System call traces`,
	Run: runRecord,
}

var (
	recordDuration string
	recordOutput   string
	recordPID      int
	recordRules    []string
)

func init() {
	recordCmd.Flags().StringVarP(&recordDuration, "duration", "d", "5m", "recording duration (e.g., 30s, 5m, 1h)")
	recordCmd.Flags().StringVarP(&recordOutput, "output", "o", "", "output file path")
	recordCmd.Flags().IntVarP(&recordPID, "pid", "p", 0, "record specific process tree")
	recordCmd.Flags().StringSliceVarP(&recordRules, "rules", "r", []string{}, "rule files to apply during recording")
}

func runRecord(cmd *cobra.Command, args []string) {
	duration, err := time.ParseDuration(recordDuration)
	if err != nil {
		log.Fatalf("Invalid duration: %v", err)
	}

	if recordOutput == "" {
		recordOutput = fmt.Sprintf("/tmp/ghostline-audit-%d.db", time.Now().Unix())
	}

	recorder := core.NewRecorder(recordOutput)
	if err := recorder.Initialize(); err != nil {
		log.Fatalf("Failed to initialize recorder: %v", err)
	}
	defer recorder.Close()

	fmt.Printf("🎯 Recording system state to: %s\n", recordOutput)
	fmt.Printf("⏱️  Duration: %v\n", duration)

	if recordPID > 0 {
		fmt.Printf("🔍 Focusing on PID: %d\n", recordPID)
	}

	// Handle interrupts gracefully
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	done := make(chan bool)
	go func() {
		if err := recorder.Start(recordPID, recordRules); err != nil {
			log.Printf("Recording error: %v", err)
		}
		done <- true
	}()

	// Wait for either duration or interrupt
	select {
	case <-time.After(duration):
		fmt.Printf("\n✅ Recording completed after %v\n", duration)
	case <-c:
		fmt.Printf("\n🛑 Recording interrupted, saving data...\n")
	case <-done:
		fmt.Printf("\n✅ Recording finished\n")
	}

	_ = recorder.Stop()

	// Show summary
	summary := recorder.GetSummary()
	fmt.Printf("\n📊 Recording Summary:\n")
	fmt.Printf("   Processes tracked: %d\n", summary.ProcessCount)
	fmt.Printf("   Network events: %d\n", summary.NetworkEvents)
	fmt.Printf("   File events: %d\n", summary.FileEvents)
	fmt.Printf("   Rule violations: %d\n", summary.RuleViolations)
	fmt.Printf("   Output file: %s (%.2f MB)\n", recordOutput, summary.FileSizeMB)
}
