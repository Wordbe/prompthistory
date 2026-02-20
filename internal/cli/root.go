// Package cli provides command-line interface for prompthistory.
package cli

import (
	"fmt"
	"os"

	"github.com/anthropics/prompthistory/internal/provider"
	"github.com/spf13/cobra"
)

var (
	// Version is set at build time
	Version = "dev"

	// Output format flag
	outputFormat string

	// Verbose flag
	verbose bool

	// Global registry
	globalRegistry *provider.Registry
)

// NewRootCommand creates the root command with the given registry
func NewRootCommand(registry *provider.Registry) *cobra.Command {
	globalRegistry = registry

	rootCmd := &cobra.Command{
		Use:   "prompthistory",
		Short: "View and search your AI coding assistant conversation history",
		Long: `prompthistory is a unified tool for viewing, searching, and exporting
conversation history from various AI coding assistants.

Supported providers:
  - Claude Code
  - OpenCode
  - (more coming soon)

Examples:
  prompthistory list                    # List recent sessions
  prompthistory show <session-id>       # Show session details
  prompthistory search "keyword"        # Search across sessions
  prompthistory export <session-id>     # Export session to markdown
  prompthistory stats                   # Show statistics`,
		Run: func(cmd *cobra.Command, args []string) {
			// Default behavior: run list command
			runList(cmd, args)
		},
	}

	// Global flags
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "format", "f", "text", "Output format (text, json)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	// Add subcommands
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newShowCmd())
	rootCmd.AddCommand(newSearchCmd())
	rootCmd.AddCommand(newExportCmd())
	rootCmd.AddCommand(newStatsCmd())
	rootCmd.AddCommand(newSummaryCmd())
	rootCmd.AddCommand(newUpdateCmd())
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("prompthistory version %s\n", Version)
		},
	})

	return rootCmd
}

// Execute creates and runs the root command (for backwards compatibility)
func Execute() {
	if globalRegistry == nil {
		fmt.Fprintln(os.Stderr, "Error: registry not initialized")
		os.Exit(1)
	}
	rootCmd := NewRootCommand(globalRegistry)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// getRegistry returns the global registry
func getRegistry() *provider.Registry {
	return globalRegistry
}
