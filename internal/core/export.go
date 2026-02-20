// Package core provides export functionality for prompthistory sessions.
package core

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
)

// ExportFormat represents the output format for exports.
type ExportFormat string

const (
	FormatMarkdown ExportFormat = "markdown"
	FormatJSON     ExportFormat = "json"
)

// ExportOptions configures export behavior.
type ExportOptions struct {
	Format           ExportFormat
	IncludeMetadata  bool
	IncludeToolCalls bool
}

// DefaultExportOptions returns default export options.
func DefaultExportOptions() ExportOptions {
	return ExportOptions{
		Format:           FormatMarkdown,
		IncludeMetadata:  true,
		IncludeToolCalls: false,
	}
}

// ExportSession exports a session to the given writer.
func ExportSession(w io.Writer, session *model.SessionWithMessages, opts ExportOptions) error {
	switch opts.Format {
	case FormatJSON:
		return exportJSON(w, session)
	default:
		return exportMarkdown(w, session, opts)
	}
}

func exportJSON(w io.Writer, session *model.SessionWithMessages) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(session)
}

func exportMarkdown(w io.Writer, session *model.SessionWithMessages, opts ExportOptions) error {
	var sb strings.Builder

	// Header
	sb.WriteString("# Conversation Session\n\n")

	// Metadata
	if opts.IncludeMetadata {
		sb.WriteString("## Session Info\n\n")
		sb.WriteString(fmt.Sprintf("- **ID**: `%s`\n", session.Session.ID))
		sb.WriteString(fmt.Sprintf("- **Provider**: %s\n", session.Session.Provider))
		if session.Session.Title != "" {
			sb.WriteString(fmt.Sprintf("- **Title**: %s\n", session.Session.Title))
		}
		if session.Session.Project != "" {
			sb.WriteString(fmt.Sprintf("- **Project**: %s\n", session.Session.Project))
		}
		sb.WriteString(fmt.Sprintf("- **Created**: %s\n", session.Session.CreatedAt.Format(time.RFC3339)))
		sb.WriteString(fmt.Sprintf("- **Updated**: %s\n", session.Session.UpdatedAt.Format(time.RFC3339)))
		sb.WriteString(fmt.Sprintf("- **Messages**: %d\n", len(session.Messages)))
		sb.WriteString("\n---\n\n")
	}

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
				if opts.IncludeToolCalls {
					sb.WriteString(fmt.Sprintf("**Tool Call: %s**\n\n", part.ToolName))
					if part.Content != "" {
						sb.WriteString("```json\n")
						sb.WriteString(part.Content)
						sb.WriteString("\n```\n\n")
					}
				}
			case model.PartTypeToolResult:
				if opts.IncludeToolCalls {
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

	sb.WriteString("\n*Exported with prompthistory*\n")

	_, err := w.Write([]byte(sb.String()))
	return err
}
