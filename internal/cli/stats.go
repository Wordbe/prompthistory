package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
	"github.com/spf13/cobra"
)

var (
	statsDays int
)

func newStatsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show usage statistics",
		Long: `Display statistics about your AI coding assistant usage.

Examples:
  prompthistory stats             # Show all-time stats
  prompthistory stats --days 7    # Show stats for last 7 days
  prompthistory stats -f json     # Output as JSON`,
		RunE: runStats,
	}

	cmd.Flags().IntVarP(&statsDays, "days", "d", 0, "Filter to last N days (0 = all time)")

	return cmd
}

func runStats(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	registry := getRegistry()
	if registry == nil {
		return fmt.Errorf("registry not initialized")
	}

	var allSessions []model.Session
	var cutoff time.Time
	if statsDays > 0 {
		cutoff = time.Now().AddDate(0, 0, -statsDays)
	}

	// Collect sessions from all providers
	providers := registry.Available()
	for _, p := range providers {
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: failed to get sessions from %s: %v\n", p.Name(), err)
			}
			continue
		}

		for _, s := range sessions {
			if statsDays > 0 && s.UpdatedAt.Before(cutoff) {
				continue
			}
			allSessions = append(allSessions, s)
		}
	}

	// Calculate stats
	stats := calculateStats(allSessions)

	// Output based on format
	switch outputFormat {
	case "json":
		return outputStatsJSON(stats)
	default:
		return outputStatsText(stats)
	}
}

type statsData struct {
	TotalSessions         int                    `json:"total_sessions"`
	TotalMessages         int                    `json:"total_messages"`
	SessionsByProvider    map[model.Provider]int `json:"sessions_by_provider"`
	SessionsByProject     map[string]int         `json:"sessions_by_project"`
	SessionsByDay         map[string]int         `json:"sessions_by_day"`
	OldestSession         time.Time              `json:"oldest_session"`
	NewestSession         time.Time              `json:"newest_session"`
	AvgMessagesPerSession float64                `json:"avg_messages_per_session"`
}

func calculateStats(sessions []model.Session) statsData {
	stats := statsData{
		SessionsByProvider: make(map[model.Provider]int),
		SessionsByProject:  make(map[string]int),
		SessionsByDay:      make(map[string]int),
	}

	if len(sessions) == 0 {
		return stats
	}

	stats.TotalSessions = len(sessions)
	stats.OldestSession = sessions[0].CreatedAt
	stats.NewestSession = sessions[0].UpdatedAt

	for _, s := range sessions {
		stats.TotalMessages += s.MessageCount
		stats.SessionsByProvider[s.Provider]++

		project := s.Project
		if project == "" {
			project = "(unknown)"
		}
		stats.SessionsByProject[project]++

		day := s.CreatedAt.Format("2006-01-02")
		stats.SessionsByDay[day]++

		if s.CreatedAt.Before(stats.OldestSession) {
			stats.OldestSession = s.CreatedAt
		}
		if s.UpdatedAt.After(stats.NewestSession) {
			stats.NewestSession = s.UpdatedAt
		}
	}

	if stats.TotalSessions > 0 {
		stats.AvgMessagesPerSession = float64(stats.TotalMessages) / float64(stats.TotalSessions)
	}

	return stats
}

func outputStatsText(stats statsData) error {
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("                    PROMPTHISTORY STATISTICS")
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	fmt.Printf("Total Sessions:     %d\n", stats.TotalSessions)
	fmt.Printf("Total Messages:     %d\n", stats.TotalMessages)
	if stats.TotalSessions > 0 {
		fmt.Printf("Avg Msgs/Session:   %.1f\n", stats.AvgMessagesPerSession)
	}
	fmt.Println()

	if !stats.OldestSession.IsZero() && !stats.NewestSession.IsZero() {
		fmt.Printf("First Session:      %s\n", stats.OldestSession.Format("2006-01-02 15:04"))
		fmt.Printf("Last Session:       %s\n", stats.NewestSession.Format("2006-01-02 15:04"))
		fmt.Println()
	}

	// Sessions by provider
	fmt.Println("Sessions by Provider:")
	for provider, count := range stats.SessionsByProvider {
		providerName := "Claude Code"
		if provider == model.ProviderOpenCode {
			providerName = "OpenCode"
		}
		fmt.Printf("  %-15s %d\n", providerName+":", count)
	}
	fmt.Println()

	// Top projects
	if len(stats.SessionsByProject) > 0 {
		fmt.Println("Top Projects:")
		type projectCount struct {
			name  string
			count int
		}
		var projects []projectCount
		for name, count := range stats.SessionsByProject {
			projects = append(projects, projectCount{name, count})
		}
		sort.Slice(projects, func(i, j int) bool {
			return projects[i].count > projects[j].count
		})

		limit := 5
		if len(projects) < limit {
			limit = len(projects)
		}
		for i := 0; i < limit; i++ {
			fmt.Printf("  %-30s %d\n", truncateString(projects[i].name, 28)+":", projects[i].count)
		}
		fmt.Println()
	}

	// Recent activity (last 7 days)
	fmt.Println("Recent Activity (last 7 days):")
	now := time.Now()
	for i := 6; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		dayStr := day.Format("2006-01-02")
		count := stats.SessionsByDay[dayStr]
		bar := strings.Repeat("█", min(count, 20))
		if count > 20 {
			bar += "+"
		}
		fmt.Printf("  %s: %-20s %d\n", day.Format("Mon 01/02"), bar, count)
	}

	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════")

	return nil
}

func outputStatsJSON(stats statsData) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(stats)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
