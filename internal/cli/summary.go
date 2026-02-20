package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
	"github.com/spf13/cobra"
)

var (
	summaryDate     string
	summaryProvider string
)

func newSummaryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "summary",
		Short: "Summarize today's prompts",
		Long: `Show a summary of today's (or a specific date's) conversation sessions and user prompts.

Examples:
  prompthistory summary                    # Summarize today's sessions
  prompthistory summary --date 2026-02-20  # Summarize a specific date
  prompthistory summary -p claude          # Filter by provider
  prompthistory summary -f json            # Output as JSON`,
		RunE: runSummary,
	}

	cmd.Flags().StringVarP(&summaryDate, "date", "d", "", "Target date (YYYY-MM-DD, default: today)")
	cmd.Flags().StringVarP(&summaryProvider, "provider", "p", "", "Filter by provider (claude-code, opencode)")

	return cmd
}

type summaryData struct {
	Date           string                   `json:"date"`
	TotalSessions  int                      `json:"total_sessions"`
	TotalMessages  int                      `json:"total_messages"`
	TotalPrompts   int                      `json:"total_prompts"`
	ActiveTimeFrom string                   `json:"active_time_from"`
	ActiveTimeTo   string                   `json:"active_time_to"`
	Projects       []projectSummary         `json:"projects"`
	Providers      map[model.Provider]int   `json:"providers"`
}

type projectSummary struct {
	Name     string           `json:"name"`
	Sessions []sessionSummary `json:"sessions"`
}

type sessionSummary struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Provider string   `json:"provider"`
	Messages int      `json:"messages"`
	Time     string   `json:"time"`
	Prompts  []string `json:"prompts"`
}

func runSummary(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	registry := getRegistry()
	if registry == nil {
		return fmt.Errorf("registry not initialized")
	}

	// Determine target date
	var targetDate time.Time
	if summaryDate != "" {
		parsed, err := time.ParseInLocation("2006-01-02", summaryDate, time.Local)
		if err != nil {
			return fmt.Errorf("invalid date format (use YYYY-MM-DD): %w", err)
		}
		targetDate = parsed
	} else {
		now := time.Now()
		targetDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	}

	dayStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.Local)
	dayEnd := dayStart.Add(24 * time.Hour)

	// Collect sessions from providers
	providers := registry.Available()
	if summaryProvider != "" {
		var filtered []model.ProviderInterface
		for _, p := range providers {
			pName := strings.ToLower(string(p.Name()))
			filterName := strings.ToLower(summaryProvider)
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

	// Filter sessions for the target date
	var todaySessions []model.Session
	for _, p := range providers {
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: failed to list sessions from %s: %v\n", p.Name(), err)
			}
			continue
		}
		for _, s := range sessions {
			if (s.CreatedAt.After(dayStart) || s.CreatedAt.Equal(dayStart)) && s.CreatedAt.Before(dayEnd) {
				todaySessions = append(todaySessions, s)
			} else if (s.UpdatedAt.After(dayStart) || s.UpdatedAt.Equal(dayStart)) && s.UpdatedAt.Before(dayEnd) {
				todaySessions = append(todaySessions, s)
			}
		}
	}

	if len(todaySessions) == 0 {
		fmt.Printf("No sessions found for %s.\n", dayStart.Format("2006-01-02"))
		return nil
	}

	// Sort by creation time
	sort.Slice(todaySessions, func(i, j int) bool {
		return todaySessions[i].CreatedAt.Before(todaySessions[j].CreatedAt)
	})

	// Build summary data
	summary := buildSummary(ctx, providers, todaySessions, dayStart)

	switch outputFormat {
	case "json":
		return outputSummaryJSON(summary)
	default:
		return outputSummaryText(summary)
	}
}

func buildSummary(ctx context.Context, providers []model.ProviderInterface, sessions []model.Session, targetDate time.Time) summaryData {
	summary := summaryData{
		Date:      targetDate.Format("2006-01-02"),
		Providers: make(map[model.Provider]int),
	}

	summary.TotalSessions = len(sessions)

	// Track active times
	var earliest, latest time.Time

	// Group by project
	projectMap := make(map[string][]sessionSummary)
	projectOrder := []string{}

	for _, s := range sessions {
		summary.TotalMessages += s.MessageCount
		summary.Providers[s.Provider]++

		// Track time range
		if earliest.IsZero() || s.CreatedAt.Before(earliest) {
			earliest = s.CreatedAt
		}
		if latest.IsZero() || s.UpdatedAt.After(latest) {
			latest = s.UpdatedAt
		}

		// Get user prompts from this session
		prompts := extractUserPrompts(ctx, providers, s)
		summary.TotalPrompts += len(prompts)

		title := s.Title
		if title == "" {
			title = "(untitled)"
			if len(prompts) > 0 {
				title = truncateString(prompts[0], 60)
			}
		}

		ss := sessionSummary{
			ID:       s.ID,
			Title:    title,
			Provider: string(s.Provider),
			Messages: s.MessageCount,
			Time:     s.CreatedAt.Format("15:04"),
			Prompts:  prompts,
		}

		project := s.Project
		if project == "" {
			project = "(unknown)"
		}

		if _, exists := projectMap[project]; !exists {
			projectOrder = append(projectOrder, project)
		}
		projectMap[project] = append(projectMap[project], ss)
	}

	if !earliest.IsZero() {
		summary.ActiveTimeFrom = earliest.Format("15:04")
	}
	if !latest.IsZero() {
		summary.ActiveTimeTo = latest.Format("15:04")
	}

	// Build project summaries in order
	for _, project := range projectOrder {
		summary.Projects = append(summary.Projects, projectSummary{
			Name:     project,
			Sessions: projectMap[project],
		})
	}

	return summary
}

// tagPattern matches XML-style tags commonly injected by system (e.g. <system-reminder>, <command-name>)
var tagPattern = regexp.MustCompile(`<[^>]+>[^<]*</[^>]+>|<[^>]+>`)

func extractUserPrompts(ctx context.Context, providers []model.ProviderInterface, s model.Session) []string {
	var prompts []string

	for _, p := range providers {
		if p.Name() != s.Provider {
			continue
		}
		messages, err := p.GetMessages(ctx, s.ID)
		if err != nil {
			continue
		}
		for _, msg := range messages {
			if msg.Role != model.RoleUser {
				continue
			}
			for _, part := range msg.Parts {
				if part.Type != model.PartTypeText {
					continue
				}
				prompt := cleanPromptText(part.Content)
				if prompt == "" {
					continue
				}
				// Collapse multiline to single line for summary
				lines := strings.Split(prompt, "\n")
				if len(lines) > 1 {
					prompt = lines[0]
					if len(prompt) < 20 && len(lines) > 1 {
						prompt = strings.Join(lines[:min(3, len(lines))], " ")
					}
				}
				prompt = truncateString(prompt, 120)
				prompts = append(prompts, prompt)
			}
		}
		break
	}

	return prompts
}

// cleanPromptText strips system-injected XML tags and command metadata from user prompt text.
func cleanPromptText(text string) string {
	cleaned := tagPattern.ReplaceAllString(text, "")
	cleaned = strings.TrimSpace(cleaned)
	return cleaned
}

func outputSummaryText(summary summaryData) error {
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("  PROMPT SUMMARY - %s\n", summary.Date)
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()

	// Overview
	fmt.Printf("  Sessions: %d  |  Messages: %d  |  Prompts: %d\n",
		summary.TotalSessions, summary.TotalMessages, summary.TotalPrompts)
	if summary.ActiveTimeFrom != "" && summary.ActiveTimeTo != "" {
		fmt.Printf("  Active: %s ~ %s\n", summary.ActiveTimeFrom, summary.ActiveTimeTo)
	}

	// Providers
	var providerStrs []string
	for p, count := range summary.Providers {
		name := "Claude Code"
		if p == model.ProviderOpenCode {
			name = "OpenCode"
		}
		providerStrs = append(providerStrs, fmt.Sprintf("%s(%d)", name, count))
	}
	if len(providerStrs) > 0 {
		fmt.Printf("  Providers: %s\n", strings.Join(providerStrs, ", "))
	}
	fmt.Println()

	// Projects
	for _, project := range summary.Projects {
		fmt.Println("───────────────────────────────────────────────────────────────")
		fmt.Printf("  [%s] %d session(s)\n", project.Name, len(project.Sessions))
		fmt.Println("───────────────────────────────────────────────────────────────")

		for _, sess := range project.Sessions {
			providerTag := "CC"
			if sess.Provider == string(model.ProviderOpenCode) {
				providerTag = "OC"
			}
			fmt.Printf("\n  %s [%s] %s (%d msgs)\n", sess.Time, providerTag, sess.Title, sess.Messages)

			if len(sess.Prompts) > 0 {
				limit := len(sess.Prompts)
				if limit > 5 {
					limit = 5
				}
				for _, prompt := range sess.Prompts[:limit] {
					fmt.Printf("    > %s\n", prompt)
				}
				if len(sess.Prompts) > 5 {
					fmt.Printf("    ... and %d more prompts\n", len(sess.Prompts)-5)
				}
			}
		}
		fmt.Println()
	}

	fmt.Println("═══════════════════════════════════════════════════════════════")

	return nil
}

func outputSummaryJSON(summary summaryData) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(summary)
}
