package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
)

// SessionViewModel represents the session detail view
type SessionViewModel struct {
	session  *model.SessionWithMessages
	viewport viewport.Model
	styles   *Styles
	keys     KeyMap
	width    int
	height   int
	ready    bool
}

// NewSessionViewModel creates a new session view model
func NewSessionViewModel(session *model.SessionWithMessages, styles *Styles, keys KeyMap) SessionViewModel {
	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().Padding(0, 1)

	m := SessionViewModel{
		session:  session,
		viewport: vp,
		styles:   styles,
		keys:     keys,
	}

	if session != nil {
		m.viewport.SetContent(m.renderContent())
	}

	return m
}

// Init initializes the model
func (m SessionViewModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m SessionViewModel) Update(msg tea.Msg) (SessionViewModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerHeight := 5
		footerHeight := 1
		m.viewport.Width = msg.Width - 4
		m.viewport.Height = msg.Height - headerHeight - footerHeight

		if !m.ready {
			m.ready = true
			if m.session != nil {
				m.viewport.SetContent(m.renderContent())
			}
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// View renders the model
func (m SessionViewModel) View() string {
	if m.session == nil {
		return m.styles.Empty.Render("No session loaded")
	}

	header := m.renderHeader()
	content := m.viewport.View()
	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		content,
		footer,
	)
}

// renderHeader renders the session header
func (m SessionViewModel) renderHeader() string {
	if m.session == nil {
		return ""
	}

	s := m.session.Session
	title := s.Title
	if title == "" {
		title = s.Project
	}
	if title == "" {
		title = "(untitled)"
	}

	// Provider badge
	providerBadge := "CC"
	badgeStyle := m.styles.ProviderBadgeCC
	if s.Provider == model.ProviderOpenCode {
		providerBadge = "OC"
		badgeStyle = m.styles.ProviderBadgeOC
	}
	badge := badgeStyle.Render(providerBadge)

	// Title line with badge
	titleLine := fmt.Sprintf("%s  %s", badge, m.styles.SessionTitle.Render(title))

	// Meta line
	metaParts := []string{
		fmt.Sprintf("%d messages", len(m.session.Messages)),
		s.UpdatedAt.Format("2006-01-02 15:04"),
	}
	if s.Directory != "" {
		metaParts = append(metaParts, truncateStringLeft(s.Directory, 40))
	}
	metaLine := m.styles.SessionMeta.Render(strings.Join(metaParts, "  •  "))

	headerContent := titleLine + "\n" + metaLine

	return m.styles.SessionHeader.Width(m.width - 4).Render(headerContent)
}

// renderFooter renders the footer with scroll info
func (m SessionViewModel) renderFooter() string {
	percent := fmt.Sprintf(" %d%% ", int(m.viewport.ScrollPercent()*100))

	helpText := m.styles.StatusBarHelp.Render("j/k scroll  •  Esc back")

	percentStyle := m.styles.StatusInfo.Render(percent)

	gap := m.width - lipgloss.Width(helpText) - lipgloss.Width(percentStyle) - 4
	if gap < 0 {
		gap = 0
	}
	filler := m.styles.StatusText.Render(strings.Repeat(" ", gap))

	return m.styles.StatusBar.Width(m.width - 4).Render(
		lipgloss.JoinHorizontal(lipgloss.Top, helpText, filler, percentStyle),
	)
}

// renderContent renders all messages
func (m SessionViewModel) renderContent() string {
	if m.session == nil || len(m.session.Messages) == 0 {
		return m.styles.Empty.Render("No messages in this session")
	}

	contentWidth := m.width - 8
	if contentWidth < 40 {
		contentWidth = 40
	}

	var parts []string
	for i, msg := range m.session.Messages {
		parts = append(parts, m.renderMessage(msg, contentWidth))
		if i < len(m.session.Messages)-1 {
			divider := m.styles.MessageDivider.Render(strings.Repeat("─", min(contentWidth, 60)))
			parts = append(parts, divider)
		}
	}

	return strings.Join(parts, "\n\n")
}

// renderMessage renders a single message
func (m SessionViewModel) renderMessage(msg model.Message, contentWidth int) string {
	var b strings.Builder

	// Role badge
	var roleBadge string
	switch msg.Role {
	case model.RoleUser:
		roleBadge = m.styles.RoleBadgeUser.Render("You")
	case model.RoleAssistant:
		roleBadge = m.styles.RoleBadgeAssist.Render("Assistant")
	case model.RoleSystem:
		roleBadge = m.styles.RoleBadgeSystem.Render("System")
	case model.RoleTool:
		roleBadge = m.styles.RoleBadgeTool.Render("Tool")
	default:
		roleBadge = m.styles.RoleBadgeUser.Render("You")
	}

	// Time
	timeStr := ""
	if !msg.CreatedAt.IsZero() {
		timeStr = m.styles.MessageTime.Render(msg.CreatedAt.Format("15:04:05"))
	}

	// Header line: badge + time
	if timeStr != "" {
		b.WriteString(roleBadge + "  " + timeStr)
	} else {
		b.WriteString(roleBadge)
	}
	b.WriteString("\n")

	// Content
	var contentParts []string
	for _, part := range msg.Parts {
		switch part.Type {
		case model.PartTypeText:
			content := wrapText(part.Content, contentWidth)
			contentParts = append(contentParts, content)
		case model.PartTypeToolUse:
			toolLabel := fmt.Sprintf("  Tool: %s", part.ToolName)
			contentParts = append(contentParts, m.styles.MessageTool.Render(toolLabel))
		case model.PartTypeToolResult:
			contentParts = append(contentParts, m.styles.MessageTool.Render("  Tool Result"))
		case model.PartTypeThinking:
			contentParts = append(contentParts, m.styles.SessionMeta.Render("  Thinking..."))
		}
	}

	content := strings.Join(contentParts, "\n")

	// Wrap assistant messages in a quote-style block
	if msg.Role == model.RoleAssistant && content != "" {
		content = m.styles.AssistBlock.Render(content)
	}

	b.WriteString(content)

	return b.String()
}

// SetSession updates the session being viewed
func (m *SessionViewModel) SetSession(session *model.SessionWithMessages) {
	m.session = session
	if session != nil {
		m.viewport.SetContent(m.renderContent())
		m.viewport.GotoTop()
	}
}

// SetSize updates the size
func (m *SessionViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	headerHeight := 5
	footerHeight := 1
	m.viewport.Width = width - 4
	m.viewport.Height = height - headerHeight - footerHeight
	if m.session != nil {
		m.viewport.SetContent(m.renderContent())
	}
}

// truncateStringLeft truncates a string from the left
func truncateStringLeft(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return "..." + s[len(s)-maxLen+3:]
}

// wrapText wraps text at the specified width
func wrapText(text string, width int) string {
	if width <= 0 {
		width = 80
	}

	var result strings.Builder
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		if len(line) <= width {
			result.WriteString(line)
		} else {
			// Simple word wrap
			words := strings.Fields(line)
			lineLen := 0
			for j, word := range words {
				if lineLen+len(word)+1 > width && lineLen > 0 {
					result.WriteString("\n")
					lineLen = 0
				}
				if lineLen > 0 {
					result.WriteString(" ")
					lineLen++
				}
				result.WriteString(word)
				lineLen += len(word)
			}
		}
		if i < len(lines)-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
