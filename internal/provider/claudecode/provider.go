package claudecode

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/anthropics/prompthistory/internal/model"
)

// Ensure Provider implements the interface
var _ model.ProviderInterface = (*Provider)(nil)

// HistoryEntry represents an entry in history.jsonl
type HistoryEntry struct {
	Display   string `json:"display"`
	Timestamp int64  `json:"timestamp"`
	Project   string `json:"project"`
	SessionID string `json:"sessionId,omitempty"`
}

// TranscriptEntry represents an entry in a transcript file
type TranscriptEntry struct {
	Type      string          `json:"type"`
	SessionID string          `json:"sessionId"`
	UUID      string          `json:"uuid"`
	Timestamp string          `json:"timestamp"`
	Message   json.RawMessage `json:"message,omitempty"`
	CWD       string          `json:"cwd"`
	Slug      string          `json:"slug,omitempty"`
}

// MessageContent represents the message field structure
type MessageContent struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// ContentPart represents a part of the content array
type ContentPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	Thinking string          `json:"thinking,omitempty"`
	ID       string          `json:"id,omitempty"`
	Name     string          `json:"name,omitempty"`
	Input    json.RawMessage `json:"input,omitempty"`
}

// Provider implements the provider interface for Claude Code
type Provider struct {
	basePath string
}

// New creates a new Claude Code provider
func New() *Provider {
	home, _ := os.UserHomeDir()
	return &Provider{
		basePath: filepath.Join(home, ".claude"),
	}
}

// NewWithPath creates a provider with a custom base path
func NewWithPath(basePath string) *Provider {
	return &Provider{basePath: basePath}
}

// Name returns the provider identifier
func (p *Provider) Name() model.Provider {
	return model.ProviderClaudeCode
}

// Available checks if Claude Code data exists
func (p *Provider) Available() bool {
	historyPath := filepath.Join(p.basePath, "history.jsonl")
	_, err := os.Stat(historyPath)
	return err == nil
}

// DataPath returns the base path
func (p *Provider) DataPath() string {
	return p.basePath
}

// ListSessions returns all available sessions
func (p *Provider) ListSessions(ctx context.Context) ([]model.Session, error) {
	historyPath := filepath.Join(p.basePath, "history.jsonl")
	file, err := os.Open(historyPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	sessionMap := make(map[string]*model.Session)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer

	for scanner.Scan() {
		var entry HistoryEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}

		sessionID := entry.SessionID
		if sessionID == "" {
			// Generate a session ID from project and timestamp if not present
			sessionID = generateSessionID(entry.Project, entry.Timestamp)
		}

		if existing, ok := sessionMap[sessionID]; ok {
			// Update existing session
			ts := time.UnixMilli(entry.Timestamp)
			if ts.After(existing.UpdatedAt) {
				existing.UpdatedAt = ts
			}
			if ts.Before(existing.CreatedAt) {
				existing.CreatedAt = ts
			}
			if existing.Title == "" && entry.Display != "" {
				existing.Title = truncateString(entry.Display, 100)
			}
			existing.MessageCount++
		} else {
			ts := time.UnixMilli(entry.Timestamp)
			sessionMap[sessionID] = &model.Session{
				ID:           sessionID,
				Provider:     model.ProviderClaudeCode,
				Project:      filepath.Base(entry.Project),
				Directory:    entry.Project,
				Title:        truncateString(entry.Display, 100),
				CreatedAt:    ts,
				UpdatedAt:    ts,
				MessageCount: 1,
			}
		}
	}

	// Also scan transcripts directory for more accurate session info
	transcriptsDir := filepath.Join(p.basePath, "transcripts")
	if entries, err := os.ReadDir(transcriptsDir); err == nil {
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".jsonl") {
				continue
			}
			sessionID := strings.TrimSuffix(entry.Name(), ".jsonl")
			if _, ok := sessionMap[sessionID]; !ok {
				info, _ := entry.Info()
				if info != nil {
					sessionMap[sessionID] = &model.Session{
						ID:        sessionID,
						Provider:  model.ProviderClaudeCode,
						Title:     sessionID,
						CreatedAt: info.ModTime(),
						UpdatedAt: info.ModTime(),
					}
				}
			}
		}
	}

	// Also scan projects directory for session transcripts
	projectsDir := filepath.Join(p.basePath, "projects")
	if entries, err := os.ReadDir(projectsDir); err == nil {
		for _, projEntry := range entries {
			if !projEntry.IsDir() {
				continue
			}
			projPath := filepath.Join(projectsDir, projEntry.Name())
			files, err := os.ReadDir(projPath)
			if err != nil {
				continue
			}
			for _, file := range files {
				if !strings.HasSuffix(file.Name(), ".jsonl") {
					continue
				}
				sessionID := strings.TrimSuffix(file.Name(), ".jsonl")
				if _, ok := sessionMap[sessionID]; !ok {
					info, _ := file.Info()
					projectName := projEntry.Name()
					// Decode project name from folder name (e.g., -Users-ree-project -> /Users/ree/project)
					projectName = strings.ReplaceAll(projectName, "-", "/")
					if info != nil {
						sessionMap[sessionID] = &model.Session{
							ID:        sessionID,
							Provider:  model.ProviderClaudeCode,
							Project:   filepath.Base(projectName),
							Directory: projectName,
							Title:     sessionID,
							CreatedAt: info.ModTime(),
							UpdatedAt: info.ModTime(),
						}
					}
				}
			}
		}
	}

	sessions := make([]model.Session, 0, len(sessionMap))
	for _, s := range sessionMap {
		sessions = append(sessions, *s)
	}

	// Sort by updated time, most recent first
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})

	return sessions, nil
}

// GetSession retrieves a session by ID
func (p *Provider) GetSession(ctx context.Context, sessionID string) (*model.Session, error) {
	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range sessions {
		if s.ID == sessionID {
			return &s, nil
		}
	}
	return nil, nil
}

// GetMessages retrieves all messages for a session
func (p *Provider) GetMessages(ctx context.Context, sessionID string) ([]model.Message, error) {
	// Try transcripts directory first
	transcriptPath := filepath.Join(p.basePath, "transcripts", sessionID+".jsonl")
	if _, err := os.Stat(transcriptPath); os.IsNotExist(err) {
		// Try projects directory
		projectsDir := filepath.Join(p.basePath, "projects")
		entries, err := os.ReadDir(projectsDir)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					potentialPath := filepath.Join(projectsDir, entry.Name(), sessionID+".jsonl")
					if _, err := os.Stat(potentialPath); err == nil {
						transcriptPath = potentialPath
						break
					}
				}
			}
		}
	}

	file, err := os.Open(transcriptPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var messages []model.Message
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 10*1024*1024) // 10MB buffer for large entries

	for scanner.Scan() {
		var entry TranscriptEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}

		// Skip non-message entries
		if entry.Type != "user" && entry.Type != "assistant" {
			continue
		}

		msg := p.parseMessage(entry)
		if msg != nil {
			messages = append(messages, *msg)
		}
	}

	return messages, nil
}

// parseMessage converts a transcript entry to a Message
func (p *Provider) parseMessage(entry TranscriptEntry) *model.Message {
	if len(entry.Message) == 0 {
		return nil
	}

	var msgContent MessageContent
	if err := json.Unmarshal(entry.Message, &msgContent); err != nil {
		return nil
	}

	role := model.RoleUser
	switch msgContent.Role {
	case "assistant":
		role = model.RoleAssistant
	case "system":
		role = model.RoleSystem
	case "tool":
		role = model.RoleTool
	}

	ts, _ := time.Parse(time.RFC3339, entry.Timestamp)

	msg := &model.Message{
		ID:        entry.UUID,
		SessionID: entry.SessionID,
		Role:      role,
		CreatedAt: ts,
		Parts:     make([]model.Part, 0),
	}

	// Parse content
	var contentStr string
	if err := json.Unmarshal(msgContent.Content, &contentStr); err == nil {
		// Content is a simple string
		msg.Parts = append(msg.Parts, model.Part{
			Type:    model.PartTypeText,
			Content: contentStr,
		})
	} else {
		// Content is an array
		var contentParts []ContentPart
		if err := json.Unmarshal(msgContent.Content, &contentParts); err == nil {
			for _, part := range contentParts {
				switch part.Type {
				case "text":
					msg.Parts = append(msg.Parts, model.Part{
						Type:    model.PartTypeText,
						Content: part.Text,
					})
				case "thinking":
					msg.Parts = append(msg.Parts, model.Part{
						Type:    model.PartTypeThinking,
						Content: part.Thinking,
					})
				case "tool_use":
					inputStr := ""
					if len(part.Input) > 0 {
						inputStr = string(part.Input)
					}
					msg.Parts = append(msg.Parts, model.Part{
						Type:     model.PartTypeToolUse,
						Content:  inputStr,
						ToolName: part.Name,
						ToolID:   part.ID,
					})
				case "tool_result":
					msg.Parts = append(msg.Parts, model.Part{
						Type:   model.PartTypeToolResult,
						ToolID: part.ID,
					})
				}
			}
		}
	}

	return msg
}

// GetSessionWithMessages retrieves a session with all its messages
func (p *Provider) GetSessionWithMessages(ctx context.Context, sessionID string) (*model.SessionWithMessages, error) {
	session, err := p.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, nil
	}

	messages, err := p.GetMessages(ctx, sessionID)
	if err != nil {
		messages = []model.Message{} // Return empty messages on error
	}

	return &model.SessionWithMessages{
		Session:  *session,
		Messages: messages,
	}, nil
}

// Search searches for messages containing the query
func (p *Provider) Search(ctx context.Context, query string) ([]model.SearchResult, error) {
	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, err
	}

	var results []model.SearchResult
	query = strings.ToLower(query)

	for _, session := range sessions {
		messages, err := p.GetMessages(ctx, session.ID)
		if err != nil {
			continue
		}

		for _, msg := range messages {
			for _, part := range msg.Parts {
				if part.Type == model.PartTypeText && strings.Contains(strings.ToLower(part.Content), query) {
					results = append(results, model.SearchResult{
						Session:    session,
						Message:    msg,
						Snippet:    extractSnippet(part.Content, query, 100),
						MatchCount: strings.Count(strings.ToLower(part.Content), query),
					})
					break // Only one result per message
				}
			}
		}
	}

	return results, nil
}

// Helper functions

func generateSessionID(project string, timestamp int64) string {
	return strings.ReplaceAll(project, "/", "-") + "-" + time.UnixMilli(timestamp).Format("20060102150405")
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func extractSnippet(content, query string, contextLen int) string {
	lowerContent := strings.ToLower(content)
	lowerQuery := strings.ToLower(query)
	idx := strings.Index(lowerContent, lowerQuery)
	if idx == -1 {
		if len(content) > contextLen*2 {
			return content[:contextLen*2] + "..."
		}
		return content
	}

	start := idx - contextLen
	if start < 0 {
		start = 0
	}
	end := idx + len(query) + contextLen
	if end > len(content) {
		end = len(content)
	}

	snippet := content[start:end]
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(content) {
		snippet = snippet + "..."
	}
	return snippet
}
