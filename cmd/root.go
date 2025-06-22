package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ghostline",
	Short: "Zero-cloud, counterintelligence-grade local observability",
	Long: `Ghostline - Military-grade local observability tool

Built for developers, red-teamers, and paranoid defenders who need 
real-time insights into what's happening on their machine.

No cloud. No leaks. Just raw signal, refined locally.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			_ = cmd.Help()
		}
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is $HOME/.ghostline.yaml)")

	// Add all subcommands
	rootCmd.AddCommand(recordCmd)
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(watchCmd)
	rootCmd.AddCommand(traceCmd)
	rootCmd.AddCommand(replayCmd)
	rootCmd.AddCommand(dashboardCmd)
	rootCmd.AddCommand(rulesCmd)
	rootCmd.AddCommand(decoyCmd)
	rootCmd.AddCommand(scanCmd)
}

var (
	verbose    bool
	configFile string
)
