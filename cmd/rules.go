package cmd

import (
	"fmt"
	"log"

	"github.com/TFMV/ghostline/internal/rules"
	"github.com/spf13/cobra"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage detection rules",
	Long:  `Create, validate, and manage YAML/TOML detection rules`,
}

var validateRulesCmd = &cobra.Command{
	Use:   "validate [file...]",
	Short: "Validate rule files",
	Run:   runValidateRules,
}

var listRulesCmd = &cobra.Command{
	Use:   "list",
	Short: "List available rules",
	Run:   runListRules,
}

var createRuleCmd = &cobra.Command{
	Use:   "create",
	Short: "Create new rule template",
	Run:   runCreateRule,
}

var (
	rulesOutput   string
	rulesTemplate string
)

func init() {
	// Add subcommands
	rulesCmd.AddCommand(validateRulesCmd)
	rulesCmd.AddCommand(listRulesCmd)
	rulesCmd.AddCommand(createRuleCmd)

	// Flags
	createRuleCmd.Flags().StringVarP(&rulesOutput, "output", "o", "", "output file")
	createRuleCmd.Flags().StringVarP(&rulesTemplate, "template", "t", "basic", "rule template (basic, network, process, file)")
}

func runValidateRules(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		log.Fatal("At least one rule file must be specified")
	}

	validator := rules.NewValidator()
	for _, file := range args {
		if err := validator.ValidateFile(file); err != nil {
			fmt.Printf("❌ %s: %v\n", file, err)
		} else {
			fmt.Printf("✅ %s: valid\n", file)
		}
	}
}

func runListRules(cmd *cobra.Command, args []string) {
	manager := rules.NewManager()
	rulesList := manager.ListRules()

	fmt.Printf("📋 Available Rules:\n\n")
	for _, rule := range rulesList {
		fmt.Printf("  %s\n", rule.Format())
	}
}

func runCreateRule(cmd *cobra.Command, args []string) {
	generator := rules.NewGenerator()

	template, err := generator.GenerateTemplate(rulesTemplate)
	if err != nil {
		log.Fatalf("Failed to generate template: %v", err)
	}

	if rulesOutput != "" {
		if err := rules.WriteToFile(rulesOutput, template); err != nil {
			log.Fatalf("Failed to write rule: %v", err)
		}
		fmt.Printf("📝 Rule template created: %s\n", rulesOutput)
	} else {
		fmt.Print(template)
	}
}
