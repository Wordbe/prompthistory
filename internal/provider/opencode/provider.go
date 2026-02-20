// Package opencode provides a provider implementation for OpenCode session data.
package opencode

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
)

// Provider implements the model.ProviderInterface for OpenCode.
type Provider struct {
	dataPath string
}

// New creates a new OpenCode provider instance.
func New() *Provider {
	return &Provider{}
}

// Name returns the provider name.
func (p *Provider) Name() model.Provider {
	return model.ProviderOpenCode
}

// Available checks if OpenCode data is accessible.
func (p *Provider) Available() bool {
	path := p.DataPath()
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// DataPath returns the path to OpenCode data directory.
func (p *Provider) DataPath() string {
	if p.dataPath != "" {
		return p.dataPath
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return filepath.Join(homeDir, ".local", "share", "opencode")
}

// SetDataPath allows overriding the default data path (useful for testing).
func (p *Provider) SetDataPath(path string) {
	p.dataPath = path
}

// openCodeSession represents the session metadata stored by OpenCode.
type openCodeSession struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// openCodeMessage represents message metadata stored by OpenCode.
type openCodeMessage struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	Model     string    `json:"model"`
}

// openCodePart represents message content/parts stored by OpenCode.
type openCodePart struct {
	ID        string          `json:"id"`
	MessageID string          `json:"message_id"`
	Type      string          `json:"type"`
	Content   json.RawMessage `json:"content"`
	// For tool use parts
	ToolName string          `json:"tool_name,omitempty"`
	ToolID   string          `json:"tool_id,omitempty"`
	Input    json.RawMessage `json:"input,omitempty"`
	// For tool result parts
	Output    string `json:"output,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ListSessions returns all sessions from OpenCode.
func (p *Provider) ListSessions(ctx context.Context) ([]model.Session, error) {
	sessionDir := filepath.Join(p.DataPath(), "storage", "session")

	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Session{}, nil
		}
		return nil, err
	}

	var sessions []model.Session
	for _, entry := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(sessionDir, entry.Name())
		session, err := p.parseSessionFile(filePath)
		if err != nil {
			// Skip files that can't be parsed
			continue
		}

		sessions = append(sessions, *session)
	}

	// Sort by UpdatedAt descending (most recent first)
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})

	return sessions, nil
}

// GetSession retrieves a specific session by ID.
func (p *Provider) GetSession(ctx context.Context, sessionID string) (*model.Session, error) {
	sessionDir := filepath.Join(p.DataPath(), "storage", "session")

	// Try direct file access first
	filePath := filepath.Join(sessionDir, sessionID+".json")
	if _, err := os.Stat(filePath); err == nil {
		return p.parseSessionFile(filePath)
	}

	// Search through all session files
	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(sessionDir, entry.Name())
		session, err := p.parseSessionFile(filePath)
		if err != nil {
			continue
		}

		if session.ID == sessionID {
			return session, nil
		}
	}

	return nil, os.ErrNotExist
}

// GetMessages retrieves all messages for a session.
func (p *Provider) GetMessages(ctx context.Context, sessionID string) ([]model.Message, error) {
	messageDir := filepath.Join(p.DataPath(), "storage", "message")
	partDir := filepath.Join(p.DataPath(), "storage", "part")

	// Load all message files
	entries, err := os.ReadDir(messageDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Message{}, nil
		}
		return nil, err
	}

	// First, collect all messages for this session
	var ocMessages []openCodeMessage
	messageFiles := make(map[string]string) // messageID -> filePath

	for _, entry := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(messageDir, entry.Name())
		msg, err := p.parseMessageFile(filePath)
		if err != nil {
			continue
		}

		if msg.SessionID == sessionID {
			ocMessages = append(ocMessages, *msg)
			messageFiles[msg.ID] = filePath
		}
	}

	// Sort messages by creation time
	sort.Slice(ocMessages, func(i, j int) bool {
		return ocMessages[i].CreatedAt.Before(ocMessages[j].CreatedAt)
	})

	// Load all parts
	partEntries, err := os.ReadDir(partDir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	// Group parts by message ID
	partsByMessage := make(map[string][]openCodePart)
	for _, entry := range partEntries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(partDir, entry.Name())
		part, err := p.parsePartFile(filePath)
		if err != nil {
			continue
		}

		// Only include parts for messages in this session
		if _, ok := messageFiles[part.MessageID]; ok {
			partsByMessage[part.MessageID] = append(partsByMessage[part.MessageID], *part)
		}
	}

	// Sort parts by creation time within each message
	for msgID := range partsByMessage {
		parts := partsByMessage[msgID]
		sort.Slice(parts, func(i, j int) bool {
			return parts[i].CreatedAt.Before(parts[j].CreatedAt)
		})
		partsByMessage[msgID] = parts
	}

	// Convert to model.Message
	var messages []model.Message
	for _, ocMsg := range ocMessages {
		msg := model.Message{
			ID:        ocMsg.ID,
			SessionID: sessionID,
			Role:      p.convertRole(ocMsg.Role),
			CreatedAt: ocMsg.CreatedAt,
			Model:     ocMsg.Model,
			Provider:  model.ProviderOpenCode,
		}

		// Convert parts
		ocParts := partsByMessage[ocMsg.ID]
		for _, ocPart := range ocParts {
			part := p.convertPart(ocPart)
			msg.Parts = append(msg.Parts, part)
		}

		messages = append(messages, msg)
	}

	return messages, nil
}

// GetSessionWithMessages retrieves a session with all its messages.
func (p *Provider) GetSessionWithMessages(ctx context.Context, sessionID string) (*model.SessionWithMessages, error) {
	session, err := p.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	messages, err := p.GetMessages(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return &model.SessionWithMessages{
		Session:  *session,
		Messages: messages,
	}, nil
}

// Search searches through session content.
func (p *Provider) Search(ctx context.Context, query string) ([]model.SearchResult, error) {
	query = strings.ToLower(query)
	var results []model.SearchResult

	// Get all sessions
	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, err
	}

	for _, session := range sessions {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// Check session title
		if strings.Contains(strings.ToLower(session.Title), query) {
			results = append(results, model.SearchResult{
				SessionID:    session.ID,
				SessionTitle: session.Title,
				MatchType:    model.MatchTypeTitle,
				Snippet:      session.Title,
				Provider:     model.ProviderOpenCode,
			})
			continue
		}

		// Search through messages
		messages, err := p.GetMessages(ctx, session.ID)
		if err != nil {
			continue
		}

		for _, msg := range messages {
			for _, part := range msg.Parts {
				if part.Type != model.PartTypeText {
					continue
				}

				text := strings.ToLower(part.Content)
				if strings.Contains(text, query) {
					snippet := p.extractSnippet(part.Content, query)
					results = append(results, model.SearchResult{
						SessionID:    session.ID,
						SessionTitle: session.Title,
						MessageID:    msg.ID,
						MatchType:    model.MatchTypeContent,
						Snippet:      snippet,
						Provider:     model.ProviderOpenCode,
					})
					// Only one result per session for content matches
					break
				}
			}
		}
	}

	return results, nil
}

// parseSessionFile reads and parses a session JSON file.
func (p *Provider) parseSessionFile(filePath string) (*model.Session, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var ocSession openCodeSession
	if err := json.Unmarshal(data, &ocSession); err != nil {
		return nil, err
	}

	return &model.Session{
		ID:        ocSession.ID,
		Title:     ocSession.Title,
		Path:      ocSession.Path,
		CreatedAt: ocSession.CreatedAt,
		UpdatedAt: ocSession.UpdatedAt,
		Provider:  model.ProviderOpenCode,
	}, nil
}

// parseMessageFile reads and parses a message JSON file.
func (p *Provider) parseMessageFile(filePath string) (*openCodeMessage, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var msg openCodeMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	return &msg, nil
}

// parsePartFile reads and parses a part JSON file.
func (p *Provider) parsePartFile(filePath string) (*openCodePart, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var part openCodePart
	if err := json.Unmarshal(data, &part); err != nil {
		return nil, err
	}

	return &part, nil
}

// convertRole converts OpenCode role to model.Role.
func (p *Provider) convertRole(role string) model.Role {
	switch strings.ToLower(role) {
	case "user":
		return model.RoleUser
	case "assistant":
		return model.RoleAssistant
	case "system":
		return model.RoleSystem
	case "tool":
		return model.RoleTool
	default:
		return model.RoleUser
	}
}

// convertPart converts an OpenCode part to model.Part.
func (p *Provider) convertPart(ocPart openCodePart) model.Part {
	part := model.Part{
		ID: ocPart.ID,
	}

	switch strings.ToLower(ocPart.Type) {
	case "text":
		part.Type = model.PartTypeText
		// Content might be a string or an object with text field
		var textContent string
		if err := json.Unmarshal(ocPart.Content, &textContent); err != nil {
			// Try as object with text field
			var obj struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(ocPart.Content, &obj); err == nil {
				textContent = obj.Text
			}
		}
		part.Content = textContent

	case "tool_use", "tool-use", "tooluse":
		part.Type = model.PartTypeToolUse
		part.ToolName = ocPart.ToolName
		part.ToolID = ocPart.ToolID
		if len(ocPart.Input) > 0 {
			part.Content = string(ocPart.Input)
		}

	case "tool_result", "tool-result", "toolresult":
		part.Type = model.PartTypeToolResult
		part.ToolID = ocPart.ToolID
		part.Content = ocPart.Output
		part.IsError = ocPart.IsError

	case "thinking":
		part.Type = model.PartTypeThinking
		var textContent string
		if err := json.Unmarshal(ocPart.Content, &textContent); err != nil {
			var obj struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(ocPart.Content, &obj); err == nil {
				textContent = obj.Text
			}
		}
		part.Content = textContent

	case "image":
		part.Type = model.PartTypeImage
		// Image content handling - could be base64 or URL
		var imgContent string
		if err := json.Unmarshal(ocPart.Content, &imgContent); err != nil {
			var obj struct {
				URL  string `json:"url"`
				Data string `json:"data"`
			}
			if err := json.Unmarshal(ocPart.Content, &obj); err == nil {
				if obj.URL != "" {
					imgContent = obj.URL
				} else {
					imgContent = obj.Data
				}
			}
		}
		part.Content = imgContent

	default:
		// Default to text type for unknown types
		part.Type = model.PartTypeText
		var textContent string
		if err := json.Unmarshal(ocPart.Content, &textContent); err != nil {
			textContent = string(ocPart.Content)
		}
		part.Content = textContent
	}

	return part
}

// extractSnippet extracts a snippet around the query match.
func (p *Provider) extractSnippet(content, query string) string {
	lowerContent := strings.ToLower(content)
	lowerQuery := strings.ToLower(query)

	idx := strings.Index(lowerContent, lowerQuery)
	if idx == -1 {
		// Return beginning of content if no match found
		if len(content) > 150 {
			return content[:150] + "..."
		}
		return content
	}

	// Extract context around the match
	start := idx - 50
	if start < 0 {
		start = 0
	}

	end := idx + len(query) + 100
	if end > len(content) {
		end = len(content)
	}

	snippet := content[start:end]

	// Add ellipsis if truncated
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(content) {
		snippet = snippet + "..."
	}

	return snippet
}

// Ensure Provider implements the interface.
var _ model.ProviderInterface = (*Provider)(nil)
