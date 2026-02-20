// Package tui provides the terminal user interface for prompthistory.
package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Colors - Refined palette with adaptive support
var (
	PrimaryColor   = lipgloss.Color("#7D56F4") // Violet
	SecondaryColor = lipgloss.Color("#73F59F") // Mint Green
	AccentColor    = lipgloss.Color("#FF75B7") // Pink
	TertiaryColor  = lipgloss.Color("#36C5F0") // Cyan
	MutedColor     = lipgloss.Color("#626262") // Gray
	SubtleColor    = lipgloss.Color("#383838") // Dark Gray
	TextColor      = lipgloss.Color("#EEEEEE") // Light
	DimColor       = lipgloss.Color("#4A4A4A") // Dim
	ErrorColor     = lipgloss.Color("#FF6B6B") // Soft Red
	WarningColor   = lipgloss.Color("#FFBD2E") // Amber
)

// Styles holds all the UI styles
type Styles struct {
	// App container
	App lipgloss.Style

	// Header
	Header      lipgloss.Style
	HeaderTitle lipgloss.Style
	HeaderInfo  lipgloss.Style

	// List styles
	List           lipgloss.Style
	ListItem       lipgloss.Style
	ListItemActive lipgloss.Style
	ListTitle      lipgloss.Style
	ListDesc       lipgloss.Style

	// Group header
	GroupHeader      lipgloss.Style
	GroupHeaderCount lipgloss.Style
	GroupLine        lipgloss.Style

	// Session view styles
	SessionHeader  lipgloss.Style
	SessionTitle   lipgloss.Style
	SessionMeta    lipgloss.Style
	MessageUser    lipgloss.Style
	MessageAssist  lipgloss.Style
	MessageSystem  lipgloss.Style
	MessageTool    lipgloss.Style
	MessageDivider lipgloss.Style
	MessageTime    lipgloss.Style
	MessageContent lipgloss.Style

	// Role badges
	RoleBadgeUser   lipgloss.Style
	RoleBadgeAssist lipgloss.Style
	RoleBadgeSystem lipgloss.Style
	RoleBadgeTool   lipgloss.Style

	// Message container styles
	AssistBlock lipgloss.Style

	// Search styles
	SearchInput     lipgloss.Style
	SearchPrompt    lipgloss.Style
	SearchResult    lipgloss.Style
	SearchHighlight lipgloss.Style

	// Status bar
	StatusBar     lipgloss.Style
	StatusKey     lipgloss.Style
	StatusText    lipgloss.Style
	StatusBarHelp lipgloss.Style
	StatusInfo    lipgloss.Style

	// Provider badges
	ProviderBadgeCC lipgloss.Style
	ProviderBadgeOC lipgloss.Style

	// Help
	HelpKey     lipgloss.Style
	HelpDesc    lipgloss.Style
	HelpSection lipgloss.Style

	// Stats
	StatTitle lipgloss.Style
	StatLabel lipgloss.Style
	StatValue lipgloss.Style
	StatBar   lipgloss.Style

	// Prompt view
	DateHeader    lipgloss.Style
	PromptPreview lipgloss.Style

	// Topic view
	TopicTitle lipgloss.Style
	TopicMeta  lipgloss.Style

	// Error/Loading
	Error   lipgloss.Style
	Loading lipgloss.Style
	Empty   lipgloss.Style
}

// DefaultStyles returns the default styling for the TUI
func DefaultStyles() *Styles {
	s := &Styles{}

	// App container
	s.App = lipgloss.NewStyle().
		Padding(1, 2)

	// Header
	s.Header = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(SubtleColor).
		MarginBottom(1).
		Padding(0, 1)

	s.HeaderTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(PrimaryColor)

	s.HeaderInfo = lipgloss.NewStyle().
		Foreground(MutedColor)

	// List styles
	s.List = lipgloss.NewStyle()

	s.ListItem = lipgloss.NewStyle().
		PaddingLeft(2)

	s.ListItemActive = lipgloss.NewStyle().
		PaddingLeft(1).
		Foreground(PrimaryColor).
		Bold(true)

	s.ListTitle = lipgloss.NewStyle().
		Foreground(TextColor)

	s.ListDesc = lipgloss.NewStyle().
		Foreground(MutedColor)

	// Group header
	s.GroupHeader = lipgloss.NewStyle().
		Bold(true).
		Foreground(TertiaryColor)

	s.GroupHeaderCount = lipgloss.NewStyle().
		Foreground(DimColor)

	s.GroupLine = lipgloss.NewStyle().
		Foreground(SubtleColor)

	// Session view styles
	s.SessionHeader = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(PrimaryColor).
		Padding(0, 1).
		MarginBottom(1)

	s.SessionTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(PrimaryColor)

	s.SessionMeta = lipgloss.NewStyle().
		Foreground(MutedColor)

	s.MessageUser = lipgloss.NewStyle().
		Foreground(TertiaryColor).
		Bold(true)

	s.MessageAssist = lipgloss.NewStyle().
		Foreground(SecondaryColor).
		Bold(true)

	s.MessageSystem = lipgloss.NewStyle().
		Foreground(WarningColor).
		Bold(true)

	s.MessageTool = lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true)

	s.MessageDivider = lipgloss.NewStyle().
		Foreground(SubtleColor)

	s.MessageTime = lipgloss.NewStyle().
		Foreground(DimColor)

	s.MessageContent = lipgloss.NewStyle()

	// Role badges
	s.RoleBadgeUser = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(TertiaryColor).
		Padding(0, 1)

	s.RoleBadgeAssist = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#1A1A2E")).
		Background(SecondaryColor).
		Padding(0, 1)

	s.RoleBadgeSystem = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#1A1A2E")).
		Background(WarningColor).
		Padding(0, 1)

	s.RoleBadgeTool = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(PrimaryColor).
		Padding(0, 1)

	// Message container - assistant quote block style
	s.AssistBlock = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderLeft(true).
		BorderForeground(SecondaryColor).
		PaddingLeft(1)

	// Search styles
	s.SearchInput = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(PrimaryColor).
		Padding(0, 1).
		MarginBottom(1)

	s.SearchPrompt = lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Bold(true)

	s.SearchResult = lipgloss.NewStyle().
		PaddingLeft(2)

	s.SearchHighlight = lipgloss.NewStyle().
		Foreground(AccentColor).
		Bold(true)

	// Status bar - segmented design
	s.StatusBar = lipgloss.NewStyle().
		Background(lipgloss.Color("#1E1E2E")).
		Foreground(lipgloss.Color("#CDD6F4"))

	s.StatusKey = lipgloss.NewStyle().
		Background(PrimaryColor).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1)

	s.StatusText = lipgloss.NewStyle().
		Background(lipgloss.Color("#1E1E2E")).
		Foreground(lipgloss.Color("#CDD6F4")).
		Padding(0, 1)

	s.StatusBarHelp = lipgloss.NewStyle().
		Background(lipgloss.Color("#1E1E2E")).
		Foreground(MutedColor).
		Padding(0, 1)

	s.StatusInfo = lipgloss.NewStyle().
		Background(lipgloss.Color("#313244")).
		Foreground(lipgloss.Color("#CDD6F4")).
		Padding(0, 1)

	// Provider badges
	s.ProviderBadgeCC = lipgloss.NewStyle().
		Background(PrimaryColor).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1)

	s.ProviderBadgeOC = lipgloss.NewStyle().
		Background(SecondaryColor).
		Foreground(lipgloss.Color("#1A1A2E")).
		Bold(true).
		Padding(0, 1)

	// Help
	s.HelpKey = lipgloss.NewStyle().
		Foreground(AccentColor).
		Bold(true)

	s.HelpDesc = lipgloss.NewStyle().
		Foreground(MutedColor)

	s.HelpSection = lipgloss.NewStyle().
		Bold(true).
		Foreground(PrimaryColor).
		MarginTop(1).
		MarginBottom(0)

	// Stats
	s.StatTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(PrimaryColor).
		MarginBottom(1)

	s.StatLabel = lipgloss.NewStyle().
		Foreground(MutedColor).
		Width(20)

	s.StatValue = lipgloss.NewStyle().
		Bold(true).
		Foreground(TextColor)

	s.StatBar = lipgloss.NewStyle().
		Foreground(PrimaryColor)

	// Prompt view
	s.DateHeader = lipgloss.NewStyle().
		Bold(true).
		Foreground(TertiaryColor)

	s.PromptPreview = lipgloss.NewStyle().
		Foreground(DimColor).
		Italic(true)

	// Topic view
	s.TopicTitle = lipgloss.NewStyle().
		Bold(true).
		Foreground(SecondaryColor)

	s.TopicMeta = lipgloss.NewStyle().
		Foreground(MutedColor)

	// Error/Loading
	s.Error = lipgloss.NewStyle().
		Foreground(ErrorColor).
		Bold(true).
		Padding(1, 2)

	s.Loading = lipgloss.NewStyle().
		Foreground(PrimaryColor).
		Padding(1, 2)

	s.Empty = lipgloss.NewStyle().
		Foreground(MutedColor).
		Padding(1, 2).
		Italic(true)

	return s
}
