package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/TFMV/ghostline/internal/decoy"
	"github.com/spf13/cobra"
)

var decoyCmd = &cobra.Command{
	Use:   "decoy",
	Short: "Manage decoy processes and honeypots",
	Long: `Deploy and manage decoy processes to detect attacks:
- Fake vulnerable services
- Honeypot processes
- Canary binaries
- Tripwire processes`,
}

var deployDecoyCmd = &cobra.Command{
	Use:   "deploy [type]",
	Short: "Deploy decoy processes",
	Run:   runDeployDecoy,
}

var listDecoysCmd = &cobra.Command{
	Use:   "list",
	Short: "List active decoys",
	Run:   runListDecoys,
}

var stopDecoyCmd = &cobra.Command{
	Use:   "stop [id]",
	Short: "Stop specific decoy",
	Run:   runStopDecoy,
}

var (
	decoyPort    int
	decoyProfile string
	decoyCount   int
)

func init() {
	// Add subcommands
	decoyCmd.AddCommand(deployDecoyCmd)
	decoyCmd.AddCommand(listDecoysCmd)
	decoyCmd.AddCommand(stopDecoyCmd)

	// Flags
	deployDecoyCmd.Flags().IntVarP(&decoyPort, "port", "p", 0, "port for network decoys")
	deployDecoyCmd.Flags().StringVar(&decoyProfile, "profile", "default", "decoy profile")
	deployDecoyCmd.Flags().IntVarP(&decoyCount, "count", "c", 1, "number of decoys to deploy")
}

func runDeployDecoy(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		log.Fatal("Decoy type must be specified (ssh, http, ftp, process)")
	}

	decoyType := args[0]
	manager := decoy.NewManager()

	config := decoy.Config{
		Type:    decoyType,
		Port:    decoyPort,
		Profile: decoyProfile,
		Count:   decoyCount,
	}

	fmt.Printf("🕳️  Deploying %s decoy(s)...\n", decoyType)

	decoys, err := manager.Deploy(config)
	if err != nil {
		log.Fatalf("Failed to deploy decoy: %v", err)
	}

	for _, d := range decoys {
		fmt.Printf("✅ Decoy deployed: %s\n", d.Info())
	}

	fmt.Printf("⚡ Press Ctrl+C to stop all decoys\n")

	// Wait for interrupt
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	fmt.Printf("\n🛑 Stopping decoys...\n")
	manager.StopAll()
}

func runListDecoys(cmd *cobra.Command, args []string) {
	manager := decoy.NewManager()
	decoys := manager.List()

	if len(decoys) == 0 {
		fmt.Printf("No active decoys\n")
		return
	}

	fmt.Printf("🕳️  Active Decoys:\n\n")
	for _, d := range decoys {
		fmt.Printf("  %s\n", d.Format())
	}
}

func runStopDecoy(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		log.Fatal("Decoy ID must be specified")
	}

	decoyID := args[0]
	manager := decoy.NewManager()

	if err := manager.Stop(decoyID); err != nil {
		log.Fatalf("Failed to stop decoy: %v", err)
	}

	fmt.Printf("🛑 Decoy %s stopped\n", decoyID)
}
