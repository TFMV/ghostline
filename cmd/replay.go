package cmd

import (
	"fmt"
	"log"

	"github.com/TFMV/ghostline/internal/core"
	"github.com/spf13/cobra"
)

var replayCmd = &cobra.Command{
	Use:   "replay",
	Short: "Replay and analyze recorded system state",
	Long: `Replay recorded system snapshots for analysis:
- Timeline visualization
- Event correlation
- Forensic analysis
- Pattern detection`,
	Run: runReplay,
}

var (
	replayFile   string
	replayStart  string
	replayEnd    string
	replaySpeed  float64
	replayFilter string
)

func init() {
	replayCmd.Flags().StringVarP(&replayFile, "file", "f", "", "recorded snapshot file")
	replayCmd.Flags().StringVar(&replayStart, "start", "", "start time (RFC3339 or relative)")
	replayCmd.Flags().StringVar(&replayEnd, "end", "", "end time (RFC3339 or relative)")
	replayCmd.Flags().Float64VarP(&replaySpeed, "speed", "s", 1.0, "playback speed multiplier")
	replayCmd.Flags().StringVar(&replayFilter, "filter", "", "event filter expression")

	_ = replayCmd.MarkFlagRequired("file")
}

func runReplay(cmd *cobra.Command, args []string) {
	player := core.NewReplayPlayer(replayFile)
	if err := player.Load(); err != nil {
		log.Fatalf("Failed to load recording: %v", err)
	}

	config := core.ReplayConfig{
		StartTime: replayStart,
		EndTime:   replayEnd,
		Speed:     replaySpeed,
		Filter:    replayFilter,
	}

	fmt.Printf("📹 Replaying: %s\n", replayFile)

	info := player.GetInfo()
	fmt.Printf("⏰ Duration: %v\n", info.Duration)
	fmt.Printf("📊 Events: %d total\n", info.EventCount)
	fmt.Printf("🎯 Speed: %.1fx\n", replaySpeed)

	if replayFilter != "" {
		fmt.Printf("🔍 Filter: %s\n", replayFilter)
	}

	fmt.Printf("\n▶ Starting playback...\n\n")

	if err := player.Play(config); err != nil {
		log.Fatalf("Playback failed: %v", err)
	}
}
