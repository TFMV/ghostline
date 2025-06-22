package cmd

import (
	"fmt"
	"log"

	"github.com/TFMV/ghostline/internal/core"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Compare two system snapshots",
	Long: `Compare system state between two snapshots to identify:
- Process changes (new/terminated/modified)
- Network configuration changes
- Filesystem modifications
- Security posture changes`,
	Run: runDiff,
}

var (
	diffFrom   string
	diffTo     string
	diffFormat string
	diffOutput string
)

func init() {
	diffCmd.Flags().StringVar(&diffFrom, "from", "", "source snapshot file or timestamp")
	diffCmd.Flags().StringVar(&diffTo, "to", "", "target snapshot file or timestamp")
	diffCmd.Flags().StringVar(&diffFormat, "format", "table", "output format (table, json, html)")
	diffCmd.Flags().StringVarP(&diffOutput, "output", "o", "", "output file (default: stdout)")

	_ = diffCmd.MarkFlagRequired("from")
	_ = diffCmd.MarkFlagRequired("to")
}

func runDiff(cmd *cobra.Command, args []string) {
	differ := core.NewDiffer()

	result, err := differ.CompareSnapshots(diffFrom, diffTo)
	if err != nil {
		log.Fatalf("Failed to compare snapshots: %v", err)
	}

	fmt.Printf("🔍 Comparing snapshots:\n")
	fmt.Printf("   From: %s\n", diffFrom)
	fmt.Printf("   To:   %s\n", diffTo)
	fmt.Printf("\n")

	renderer := core.NewDiffRenderer(diffFormat)
	output, err := renderer.Render(result)
	if err != nil {
		log.Fatalf("Failed to render diff: %v", err)
	}

	if diffOutput != "" {
		if err := core.WriteToFile(diffOutput, output); err != nil {
			log.Fatalf("Failed to write output: %v", err)
		}
		fmt.Printf("📄 Diff report saved to: %s\n", diffOutput)
	} else {
		fmt.Print(output)
	}
}
