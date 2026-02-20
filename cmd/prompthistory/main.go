// Package main is the entry point for the prompthistory application.
// It initializes the provider registry, registers available providers,
// and launches either the TUI (default) or CLI mode.
package main

import (
	"fmt"
	"os"

	"github.com/anthropics/prompthistory/internal/cli"
	"github.com/anthropics/prompthistory/internal/provider"
	"github.com/anthropics/prompthistory/internal/provider/claudecode"
	"github.com/anthropics/prompthistory/internal/provider/opencode"
	"github.com/anthropics/prompthistory/internal/tui"
)

func main() {
	// Create a new provider registry
	registry := provider.NewRegistry()

	// Register the Claude Code provider
	claudeCodeProvider := claudecode.New()
	registry.Register(claudeCodeProvider)

	// Register the OpenCode provider
	openCodeProvider := opencode.New()
	registry.Register(openCodeProvider)

	// Check if CLI mode is requested
	if len(os.Args) > 1 {
		arg := os.Args[1]
		// If --cli flag or any subcommand is provided, use CLI mode
		if arg == "--cli" {
			// Remove --cli flag and run CLI
			os.Args = append(os.Args[:1], os.Args[2:]...)
			runCLI(registry)
			return
		}
		// If it's a known subcommand, run in CLI mode
		if isSubcommand(arg) {
			runCLI(registry)
			return
		}
		// If --help or -h, show help
		if arg == "--help" || arg == "-h" {
			printUsage()
			return
		}
		// If --version or -v
		if arg == "--version" || arg == "-V" {
			fmt.Printf("prompthistory version %s\n", cli.Version)
			return
		}
	}

	// Default: run TUI mode
	if err := tui.Run(registry); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// isSubcommand checks if the argument is a known CLI subcommand
func isSubcommand(arg string) bool {
	subcommands := []string{"list", "show", "search", "export", "stats", "summary", "update", "version"}
	for _, cmd := range subcommands {
		if arg == cmd {
			return true
		}
	}
	return false
}

// runCLI runs the CLI mode
func runCLI(registry *provider.Registry) {
	rootCmd := cli.NewRootCommand(registry)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// printUsage prints the usage information
func printUsage() {
	fmt.Println(`prompthistory - View and search your AI coding assistant conversation history

Usage:
  prompthistory              Launch interactive TUI (default)
  prompthistory <command>    Run CLI command
  prompthistory --cli        Force CLI mode

Commands:
  list      List conversation sessions
  show      Show session details
  search    Search across sessions
  export    Export session to file
  stats     Show statistics
  summary   Summarize today's prompts
  update    Update to the latest version

Flags:
  -h, --help      Show help
  -V, --version   Show version

Examples:
  prompthistory                    # Launch TUI
  prompthistory list               # List sessions (CLI)
  prompthistory show <id>          # Show session (CLI)
  prompthistory search "keyword"   # Search (CLI)`)
}
