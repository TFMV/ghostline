package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/TFMV/ghostline/internal/core"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch system in real-time with rule-based alerts",
	Long: `Monitor system activity in real-time and trigger alerts based on:
- Custom YAML/TOML detection rules
- Behavioral anomaly detection
- Process tree changes
- Network activity patterns`,
	Run: runWatch,
}

var (
	watchRules    []string
	watchOutput   string
	watchInterval string
	watchQuiet    bool
)

func init() {
	watchCmd.Flags().StringSliceVarP(&watchRules, "rule", "r", []string{}, "rule files to monitor")
	watchCmd.Flags().StringVarP(&watchOutput, "output", "o", "", "log alerts to file")
	watchCmd.Flags().StringVarP(&watchInterval, "interval", "i", "1s", "monitoring interval")
	watchCmd.Flags().BoolVarP(&watchQuiet, "quiet", "q", false, "suppress normal output")
}

func runWatch(cmd *cobra.Command, args []string) {
	if len(watchRules) == 0 {
		log.Fatal("At least one rule file must be specified with --rule")
	}

	watcher := core.NewWatcher()
	if err := watcher.LoadRules(watchRules); err != nil {
		log.Fatalf("Failed to load rules: %v", err)
	}

	if !watchQuiet {
		fmt.Printf("👁️  Starting real-time monitoring...\n")
		fmt.Printf("📋 Loaded %d rule(s)\n", len(watchRules))
		if watchOutput != "" {
			fmt.Printf("📝 Logging to: %s\n", watchOutput)
		}
		fmt.Printf("⚡ Press Ctrl+C to stop\n\n")
	}

	// Handle graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// Start monitoring
	alerts := make(chan core.Alert, 100)
	go func() {
		if err := watcher.Start(alerts, watchInterval); err != nil {
			log.Printf("Watcher error: %v", err)
		}
	}()

	// Handle alerts
	go func() {
		for alert := range alerts {
			if !watchQuiet {
				fmt.Printf("🚨 ALERT: %s\n", alert.Format())
			}
			if watchOutput != "" {
				_ = core.LogAlert(watchOutput, alert)
			}
		}
	}()

	// Wait for interrupt
	<-c
	fmt.Printf("\n🛑 Stopping monitor...\n")
	watcher.Stop()
	close(alerts)
}
