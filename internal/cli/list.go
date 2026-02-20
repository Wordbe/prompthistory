package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
	"github.com/spf13/cobra"
)

var (
	listLimit    int
	listProvider string
	listAll      bool
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List conversation sessions",
		Long: `List conversation sessions from all or specific AI coding assistant providers.

Examples:
  prompthistory list                    # List recent sessions (default limit: 20)
  prompthistory list --limit 50         # List 50 sessions
  prompthistory list --provider claude  # List only Claude Code sessions
  prompthistory list --all              # List all sessions
  prompthistory list -f json            # Output as JSON`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runList(cmd, args)
		},
	}

	cmd.Flags().IntVarP(&listLimit, "limit", "n", 20, "Maximum number of sessions to list")
	cmd.Flags().StringVarP(&listProvider, "provider", "p", "", "Filter by provider (claude-code, opencode)")
	cmd.Flags().BoolVarP(&listAll, "all", "a", false, "List all sessions (ignores limit)")

	return cmd
}

func runList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	registry := getRegistry()
	if registry == nil {
		return fmt.Errorf("registry not initialized")
	}

	var allSessions []model.Session

	// Get providers to query
	providers := registry.Available()
	if listProvider != "" {
		// Filter by provider name
		var filtered []model.ProviderInterface
		for _, p := range providers {
			pName := strings.ToLower(string(p.Name()))
			filterName := strings.ToLower(listProvider)
			if strings.Contains(pName, filterName) || strings.Contains(filterName, pName) {
				filtered = append(filtered, p)
			}
		}
		providers = filtered
	}

	if len(providers) == 0 {
		fmt.Println("No providers available.")
		return nil
	}

	// Collect sessions from all providers
	for _, p := range providers {
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: failed to list sessions from %s: %v\n", p.Name(), err)
			}
			continue
		}
		allSessions = append(allSessions, sessions...)
	}

	// Sort by updated time (newest first)
	sort.Slice(allSessions, func(i, j int) bool {
		return allSessions[i].UpdatedAt.After(allSessions[j].UpdatedAt)
	})

	// Apply limit
	if !listAll && listLimit > 0 && len(allSessions) > listLimit {
		allSessions = allSessions[:listLimit]
	}

	// Output based on format
	switch outputFormat {
	case "json":
		return outputListJSON(allSessions)
	default:
		return outputListText(allSessions)
	}
}

func outputListText(sessions []model.Session) error {
	if len(sessions) == 0 {
		fmt.Println("No sessions found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPROVIDER\tTITLE\tMESSAGES\tUPDATED")
	fmt.Fprintln(w, "--\t--------\t-----\t--------\t-------")

	for _, s := range sessions {
		title := truncateString(s.Title, 40)
		if title == "" {
			title = truncateString(s.Project, 40)
		}
		if title == "" {
			title = "(untitled)"
		}
		updated := formatRelativeTime(s.UpdatedAt)

		providerShort := "[CC]"
		if s.Provider == model.ProviderOpenCode {
			providerShort = "[OC]"
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n",
			truncateString(s.ID, 12),
			providerShort,
			title,
			s.MessageCount,
			updated,
		)
	}

	return w.Flush()
}

func outputListJSON(sessions []model.Session) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(sessions)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func formatRelativeTime(t time.Time) string {
	if t.IsZero() {
		return "unknown"
	}

	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		mins := int(diff.Minutes())
		if mins == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", mins)
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case diff < 7*24*time.Hour:
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "yesterday"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("2006-01-02")
	}
}
