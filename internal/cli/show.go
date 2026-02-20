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
	showProvider   string
	showRaw        bool
	showNoTruncate bool
)

func newShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <session-id>",
		Short: "Show session details",
		Long: `Show detailed conversation history for a specific session.

Examples:
  prompthistory show abc123             # Show session by ID
  prompthistory show abc                # Partial ID matching
  prompthistory show abc123 --raw       # Show raw message data
  prompthistory show abc123 -f json     # Output as JSON`,
		Args: cobra.ExactArgs(1),
		RunE: runShow,
	}

	cmd.Flags().StringVarP(&showProvider, "provider", "p", "", "Filter by provider")
	cmd.Flags().BoolVarP(&showRaw, "raw", "r", false, "Show raw message data")
	cmd.Flags().BoolVar(&showNoTruncate, "no-truncate", false, "Don't truncate long content")

	return cmd
}

func runShow(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	registry := getRegistry()
	if registry == nil {
		return fmt.Errorf("registry not initialized")
	}

	sessionID := args[0]

	// Try to find the session
	var foundSession *model.SessionWithMessages

	providers := registry.Available()
	for _, p := range providers {
		// Check if provider matches filter
		if showProvider != "" {
			pName := strings.ToLower(string(p.Name()))
			if !strings.Contains(pName, strings.ToLower(showProvider)) {
				continue
			}
		}

		// Try exact match first
		session, err := p.GetSessionWithMessages(ctx, sessionID)
		if err == nil && session != nil {
			foundSession = session
			break
		}

		// Try partial match
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			continue
		}

		for _, s := range sessions {
			if strings.HasPrefix(s.ID, sessionID) || strings.Contains(s.ID, sessionID) {
				session, err := p.GetSessionWithMessages(ctx, s.ID)
				if err == nil && session != nil {
					foundSession = session
					break
				}
			}
		}

		if foundSession != nil {
			break
		}
	}

	if foundSession == nil {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	// Output based on format
	switch outputFormat {
	case "json":
		return outputShowJSON(foundSession)
	default:
		return outputShowText(foundSession)
	}
}

func outputShowText(session *model.SessionWithMessages) error {
	// Print session header
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")
	fmt.Printf("Session: %s\n", session.Session.ID)
	fmt.Printf("Provider: %s\n", session.Session.Provider)
	if session.Session.Title != "" {
		fmt.Printf("Title: %s\n", session.Session.Title)
	}
	if session.Session.Project != "" {
		fmt.Printf("Project: %s\n", session.Session.Project)
	}
	if session.Session.Directory != "" {
		fmt.Printf("Directory: %s\n", session.Session.Directory)
	}
	fmt.Printf("Created: %s\n", session.Session.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Updated: %s\n", session.Session.UpdatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Messages: %d\n", len(session.Messages))
	fmt.Printf("═══════════════════════════════════════════════════════════════\n\n")

	// Print messages
	for i, msg := range session.Messages {
		roleLabel := "You"
		roleColor := "\033[1;34m" // Blue
		switch msg.Role {
		case model.RoleAssistant:
			roleLabel = "Assistant"
			roleColor = "\033[1;32m" // Green
		case model.RoleSystem:
			roleLabel = "System"
			roleColor = "\033[1;33m" // Yellow
		case model.RoleTool:
			roleLabel = "Tool"
			roleColor = "\033[1;35m" // Magenta
		}

		fmt.Printf("%s%s\033[0m (%s):\n", roleColor, roleLabel, msg.CreatedAt.Format("15:04:05"))

		for _, part := range msg.Parts {
			switch part.Type {
			case model.PartTypeText:
				content := part.Content
				if !showNoTruncate && len(content) > 2000 {
					content = content[:2000] + "\n... [truncated, use --no-truncate to see full content]"
				}
				fmt.Printf("%s\n", content)
			case model.PartTypeToolUse:
				fmt.Printf("\033[1;36m[Tool Call: %s]\033[0m\n", part.ToolName)
				if showRaw && part.Content != "" {
					content := part.Content
					if !showNoTruncate && len(content) > 500 {
						content = content[:500] + "..."
					}
					fmt.Printf("  Input: %s\n", content)
				}
			case model.PartTypeToolResult:
				fmt.Printf("\033[1;36m[Tool Result]\033[0m\n")
				if showRaw && part.Content != "" {
					content := part.Content
					if !showNoTruncate && len(content) > 500 {
						content = content[:500] + "..."
					}
					fmt.Printf("  Output: %s\n", content)
				}
			case model.PartTypeThinking:
				if showRaw {
					fmt.Printf("\033[1;90m[Thinking]\033[0m\n")
					content := part.Content
					if !showNoTruncate && len(content) > 500 {
						content = content[:500] + "..."
					}
					fmt.Printf("  %s\n", content)
				}
			}
		}

		if i < len(session.Messages)-1 {
			fmt.Println()
			fmt.Println("───────────────────────────────────────────────────────────────")
			fmt.Println()
		}
	}

	return nil
}

func outputShowJSON(session *model.SessionWithMessages) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(session)
}
