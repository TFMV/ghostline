package cmd

import (
	"fmt"
	"log"

	"github.com/TFMV/ghostline/internal/tui"
	"github.com/spf13/cobra"
)

var dashboardCmd = &cobra.Command{
	Use:     "dashboard",
	Aliases: []string{"dash", "tui"},
	Short:   "Launch interactive TUI dashboard",
	Long: `Launch the terminal user interface dashboard for real-time monitoring:
- Live process tree visualization
- Network connection monitoring
- File system activity
- Rule violation alerts`,
	Run: runDashboard,
}

var (
	dashboardRefresh string
	dashboardTheme   string
)

func init() {
	dashboardCmd.Flags().StringVarP(&dashboardRefresh, "refresh", "r", "1s", "refresh interval")
	dashboardCmd.Flags().StringVar(&dashboardTheme, "theme", "dark", "UI theme (dark, light)")
}

func runDashboard(cmd *cobra.Command, args []string) {
	fmt.Printf("🎛️  Launching Ghostline Dashboard...\n")

	dashboard := tui.NewDashboard()
	dashboard.SetRefreshInterval(dashboardRefresh)
	dashboard.SetTheme(dashboardTheme)

	if err := dashboard.Run(); err != nil {
		log.Fatalf("Dashboard failed: %v", err)
	}
}
