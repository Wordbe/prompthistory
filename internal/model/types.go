package model

import (
	"context"
	"time"
)

// Provider identifies the source AI CLI tool
type Provider string

const (
	ProviderClaudeCode Provider = "claude-code"
	ProviderOpenCode   Provider = "opencode"
)

// String returns the string representation of the provider
func (p Provider) String() string {
	return string(p)
}

// Role represents the message sender
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleSystem    Role = "system"
	RoleTool      Role = "tool"
)

// PartType identifies the type of content in a message part
type PartType string

const (
	PartTypeText       PartType = "text"
	PartTypeToolUse    PartType = "tool_use"
	PartTypeToolResult PartType = "tool_result"
	PartTypeThinking   PartType = "thinking"
	PartTypeImage      PartType = "image"
)

// MatchType identifies the type of search match
type MatchType string

const (
	MatchTypeTitle   MatchType = "title"
	MatchTypeContent MatchType = "content"
)

// Session represents a conversation session from any provider
type Session struct {
	ID           string    `json:"id"`
	Provider     Provider  `json:"provider"`
	Project      string    `json:"project"`
	Path         string    `json:"path,omitempty"`
	Directory    string    `json:"directory"`
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	Model        string    `json:"model,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	StartTime    time.Time `json:"start_time"`
	MessageCount int       `json:"message_count"`
}

// Message represents a single message in a conversation
type Message struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	Role      Role      `json:"role"`
	Model     string    `json:"model,omitempty"`
	Provider  Provider  `json:"provider,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Parts     []Part    `json:"parts"`
}

// Part represents a piece of content within a message
type Part struct {
	ID       string   `json:"id,omitempty"`
	Type     PartType `json:"type"`
	Content  string   `json:"content"`
	ToolName string   `json:"tool_name,omitempty"`
	ToolID   string   `json:"tool_id,omitempty"`
	IsError  bool     `json:"is_error,omitempty"`
}

// SessionWithMessages combines session metadata with its messages
type SessionWithMessages struct {
	Session  Session   `json:"session"`
	Messages []Message `json:"messages"`
}

// SearchResult represents a search hit
type SearchResult struct {
	SessionID    string    `json:"session_id"`
	SessionTitle string    `json:"session_title"`
	MessageID    string    `json:"message_id,omitempty"`
	MatchType    MatchType `json:"match_type"`
	Snippet      string    `json:"snippet"`
	MatchCount   int       `json:"match_count"`
	Provider     Provider  `json:"provider"`
	Session      Session   `json:"session,omitempty"`
	Message      Message   `json:"message,omitempty"`
}

// Stats represents usage statistics
type Stats struct {
	TotalSessions      int              `json:"total_sessions"`
	TotalMessages      int              `json:"total_messages"`
	SessionsByProvider map[Provider]int `json:"sessions_by_provider"`
	SessionsByProject  map[string]int   `json:"sessions_by_project"`
	OldestSession      time.Time        `json:"oldest_session"`
	NewestSession      time.Time        `json:"newest_session"`
}

// ProviderInterface defines the interface for AI CLI history providers
type ProviderInterface interface {
	// Name returns the provider identifier
	Name() Provider

	// Available checks if this provider's data exists on the system
	Available() bool

	// DataPath returns the base path where this provider stores data
	DataPath() string

	// ListSessions returns all available sessions
	ListSessions(ctx context.Context) ([]Session, error)

	// GetSession retrieves a session by ID
	GetSession(ctx context.Context, sessionID string) (*Session, error)

	// GetMessages retrieves all messages for a session
	GetMessages(ctx context.Context, sessionID string) ([]Message, error)

	// GetSessionWithMessages retrieves a session with all its messages
	GetSessionWithMessages(ctx context.Context, sessionID string) (*SessionWithMessages, error)

	// Search searches for messages containing the query
	Search(ctx context.Context, query string) ([]SearchResult, error)
}
