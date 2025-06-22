package cmd

import (
	"fmt"
	"log"
	"strconv"

	"github.com/TFMV/ghostline/internal/core"
	"github.com/spf13/cobra"
)

var traceCmd = &cobra.Command{
	Use:   "trace",
	Short: "Trace process execution and system calls",
	Long: `Trace process activities including:
- Process tree relationships
- System call monitoring  
- File system access patterns
- Network operations`,
	Run: runTrace,
}

var (
	tracePID      int
	traceTree     bool
	traceSysCalls bool
	traceDepth    int
	traceFollow   bool
)

func init() {
	traceCmd.Flags().IntVarP(&tracePID, "pid", "p", 0, "PID to trace")
	traceCmd.Flags().BoolVar(&traceTree, "tree", false, "show full process tree")
	traceCmd.Flags().BoolVar(&traceSysCalls, "syscalls", false, "trace system calls")
	traceCmd.Flags().IntVarP(&traceDepth, "depth", "d", 0, "maximum tree depth (0 = unlimited)")
	traceCmd.Flags().BoolVarP(&traceFollow, "follow", "f", false, "follow new child processes")

	_ = traceCmd.MarkFlagRequired("pid")
}

func runTrace(cmd *cobra.Command, args []string) {
	if tracePID == 0 && len(args) > 0 {
		pid, err := strconv.Atoi(args[0])
		if err != nil {
			log.Fatalf("Invalid PID: %s", args[0])
		}
		tracePID = pid
	}

	if tracePID == 0 {
		log.Fatal("PID is required")
	}

	tracer := core.NewTracer()
	config := core.TraceConfig{
		PID:        tracePID,
		ShowTree:   traceTree,
		SysCalls:   traceSysCalls,
		MaxDepth:   traceDepth,
		FollowFork: traceFollow,
	}

	fmt.Printf("🔍 Tracing PID %d...\n", tracePID)
	if traceTree {
		fmt.Printf("🌳 Process tree mode enabled\n")
	}
	if traceSysCalls {
		fmt.Printf("🔧 System call tracing enabled\n")
	}
	fmt.Printf("⚡ Press Ctrl+C to stop\n\n")

	if err := tracer.Start(config); err != nil {
		log.Fatalf("Failed to start tracing: %v", err)
	}
}
