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
	exportProvider     string
	exportFormat       string
	exportOutput       string
	exportIncludeTools bool
)

func newExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export <session-id>",
		Short: "Export session to file",
		Long: `Export a conversation session to markdown or JSON format.

Examples:
  prompthistory export abc123                    # Export to stdout as markdown
  prompthistory export abc123 -o session.md     # Export to file
  prompthistory export abc123 --format json     # Export as JSON
  prompthistory export abc123 --include-tools   # Include tool calls`,
		Args: cobra.ExactArgs(1),
		RunE: runExport,
	}

	cmd.Flags().StringVarP(&exportProvider, "provider", "p", "", "Filter by provider")
	cmd.Flags().StringVar(&exportFormat, "format", "markdown", "Export format (markdown, json)")
	cmd.Flags().StringVarP(&exportOutput, "output", "o", "", "Output file (default: stdout)")
	cmd.Flags().BoolVar(&exportIncludeTools, "include-tools", false, "Include tool call details")

	return cmd
}

func runExport(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	registry := getRegistry()
	if registry == nil {
		return fmt.Errorf("registry not initialized")
	}

	sessionID := args[0]

	// Find the session
	var foundSession *model.SessionWithMessages

	providers := registry.Available()
	for _, p := range providers {
		if exportProvider != "" {
			pName := strings.ToLower(string(p.Name()))
			if !strings.Contains(pName, strings.ToLower(exportProvider)) {
				continue
			}
		}

		// Try exact match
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
			if strings.HasPrefix(s.ID, sessionID) {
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

	// Generate output
	var output string
	var err error

	switch exportFormat {
	case "json":
		output, err = exportJSON(foundSession)
	default:
		output, err = exportMarkdown(foundSession)
	}

	if err != nil {
		return err
	}

	// Write output
	if exportOutput != "" {
		return os.WriteFile(exportOutput, []byte(output), 0644)
	}

	fmt.Print(output)
	return nil
}

func exportMarkdown(session *model.SessionWithMessages) (string, error) {
	var sb strings.Builder

	// Header
	sb.WriteString("# Conversation Session\n\n")

	// Metadata
	sb.WriteString("## Session Info\n\n")
	sb.WriteString(fmt.Sprintf("- **ID**: `%s`\n", session.Session.ID))
	sb.WriteString(fmt.Sprintf("- **Provider**: %s\n", session.Session.Provider))
	if session.Session.Title != "" {
		sb.WriteString(fmt.Sprintf("- **Title**: %s\n", session.Session.Title))
	}
	if session.Session.Project != "" {
		sb.WriteString(fmt.Sprintf("- **Project**: %s\n", session.Session.Project))
	}
	if session.Session.Directory != "" {
		sb.WriteString(fmt.Sprintf("- **Directory**: `%s`\n", session.Session.Directory))
	}
	sb.WriteString(fmt.Sprintf("- **Created**: %s\n", session.Session.CreatedAt.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("- **Updated**: %s\n", session.Session.UpdatedAt.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("- **Messages**: %d\n", len(session.Messages)))
	sb.WriteString("\n---\n\n")

	// Messages
	sb.WriteString("## Conversation\n\n")

	for _, msg := range session.Messages {
		roleLabel := "**You**"
		switch msg.Role {
		case model.RoleAssistant:
			roleLabel = "**Assistant**"
		case model.RoleSystem:
			roleLabel = "**System**"
		case model.RoleTool:
			roleLabel = "**Tool**"
		}

		sb.WriteString(fmt.Sprintf("### %s (%s)\n\n", roleLabel, msg.CreatedAt.Format("15:04:05")))

		for _, part := range msg.Parts {
			switch part.Type {
			case model.PartTypeText:
				sb.WriteString(part.Content)
				sb.WriteString("\n\n")
			case model.PartTypeToolUse:
				if exportIncludeTools {
					sb.WriteString(fmt.Sprintf("**Tool Call: %s**\n\n", part.ToolName))
					if part.Content != "" {
						sb.WriteString("```json\n")
						sb.WriteString(part.Content)
						sb.WriteString("\n```\n\n")
					}
				}
			case model.PartTypeToolResult:
				if exportIncludeTools {
					sb.WriteString("**Tool Result:**\n\n")
					if part.Content != "" {
						sb.WriteString("```\n")
						content := part.Content
						if len(content) > 1000 {
							content = content[:1000] + "\n... [truncated]"
						}
						sb.WriteString(content)
						sb.WriteString("\n```\n\n")
					}
				}
			}
		}

		sb.WriteString("---\n\n")
	}

	sb.WriteString("\n*Exported with [prompthistory](https://github.com/anthropics/prompthistory)*\n")

	return sb.String(), nil
}

func exportJSON(session *model.SessionWithMessages) (string, error) {
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
