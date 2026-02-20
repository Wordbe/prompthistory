package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/prompthistory/internal/model"
	"github.com/spf13/cobra"
)

var (
	searchProvider string
	searchLimit    int
)

func newSearchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search across sessions",
		Long: `Search for keywords or phrases across all conversation sessions.

Examples:
  prompthistory search "error handling"    # Search for phrase
  prompthistory search api -n 50           # Limit to 50 results
  prompthistory search bug -p claude       # Search only Claude Code sessions
  prompthistory search login -f json       # Output as JSON`,
		Args: cobra.ExactArgs(1),
		RunE: runSearch,
	}

	cmd.Flags().StringVarP(&searchProvider, "provider", "p", "", "Filter by provider")
	cmd.Flags().IntVarP(&searchLimit, "limit", "n", 20, "Maximum number of results")

	return cmd
}

func runSearch(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	registry := getRegistry()
	if registry == nil {
		return fmt.Errorf("registry not initialized")
	}

	query := args[0]
	var allResults []model.SearchResult

	providers := registry.Available()
	for _, p := range providers {
		// Check if provider matches filter
		if searchProvider != "" {
			pName := strings.ToLower(string(p.Name()))
			if !strings.Contains(pName, strings.ToLower(searchProvider)) {
				continue
			}
		}

		results, err := p.Search(ctx, query)
		if err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: search failed for %s: %v\n", p.Name(), err)
			}
			continue
		}

		allResults = append(allResults, results...)
	}

	// Apply limit
	if searchLimit > 0 && len(allResults) > searchLimit {
		allResults = allResults[:searchLimit]
	}

	// Output based on format
	switch outputFormat {
	case "json":
		return outputSearchJSON(allResults)
	default:
		return outputSearchText(allResults, query)
	}
}

func outputSearchText(results []model.SearchResult, query string) error {
	if len(results) == 0 {
		fmt.Printf("No results found for: %s\n", query)
		return nil
	}

	fmt.Printf("Found %d results for: %s\n\n", len(results), query)

	for i, r := range results {
		providerShort := "[CC]"
		if r.Provider == model.ProviderOpenCode {
			providerShort = "[OC]"
		}

		title := r.SessionTitle
		if title == "" {
			title = r.Session.Title
		}
		if title == "" {
			title = r.Session.Project
		}
		if title == "" {
			title = "(untitled)"
		}

		sessionID := r.SessionID
		if sessionID == "" {
			sessionID = r.Session.ID
		}

		fmt.Printf("%d. %s %s\n", i+1, providerShort, truncateString(title, 50))
		fmt.Printf("   Session: %s\n", truncateString(sessionID, 40))
		if r.Snippet != "" {
			// Highlight query in snippet
			snippet := r.Snippet
			snippet = strings.ReplaceAll(snippet, "\n", " ")
			if len(snippet) > 150 {
				snippet = snippet[:150] + "..."
			}
			fmt.Printf("   ...%s...\n", snippet)
		}
		fmt.Println()
	}

	return nil
}

func outputSearchJSON(results []model.SearchResult) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}
