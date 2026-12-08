package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "deps-cleaner",
	Short:   "Clean your space by removing dependencies folders.",
	Long:    `deps-cleaner is a cli that helps you in cleaning your space by removing dependencies folders that can be recreated very easily.`,
	Version: version,
}

var updateLocalConfigurationWithRemote = &cobra.Command{
	Use:   "update:config",
	Short: "Update local configuration with remote configuration",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if err := updateLocalConfigurationWithRemoteConfig(); err != nil {
			printError("Failed to update config: " + err.Error())
		}
		fmt.Println("Config updated successfully...")
	},
}

var cleanDependencies = &cobra.Command{
	Use:   "clean [directory]",
	Short: "Clean dependencies",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dirToClean := "."
		if len(args) > 0 {
			dirToClean = args[0]
		}

		dirToClean, isValid := validatePath(dirToClean, false, true)
		if !isValid {
			printError("Directory " + dirToClean + " is invalid.")
		}

		if !skipConfirmation && !isDryRun {
			promptForConfirmation("Are you sure, you want to remove dependencies in this folder - " + dirToClean)
		}

		cleanDir(dirToClean)
	},
}

var updateLocalConfig = &cobra.Command{
	Use:     "config <deps|ignore> <name>",
	Short:   "Update local configuration with your custom inputs",
	Example: "  deps-cleaner config --action add deps .terraform\n  deps-cleaner config --action remove ignore .git",
	Args:    cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		updateValuesInLocalConfig(args)
	},
}
