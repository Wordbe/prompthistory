package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
)

// ActivityData represents daily session counts for the activity timeline
type ActivityData struct {
	Date  time.Time
	Count int
}

// StatsViewModel represents the statistics view
type StatsViewModel struct {
	stats    *model.Stats
	activity []ActivityData // Sessions per day for last 7 days
	viewport viewport.Model
	styles   *Styles
	keys     KeyMap
	width    int
	height   int
	ready    bool
}

// NewStatsViewModel creates a new stats view model
func NewStatsViewModel(styles *Styles, keys KeyMap) StatsViewModel {
	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().Padding(0, 1)

	return StatsViewModel{
		viewport: vp,
		styles:   styles,
		keys:     keys,
	}
}

// Init initializes the model
func (m StatsViewModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m StatsViewModel) Update(msg tea.Msg) (StatsViewModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerHeight := 4
		footerHeight := 1
		m.viewport.Width = msg.Width - 4
		m.viewport.Height = msg.Height - headerHeight - footerHeight

		if !m.ready {
			m.ready = true
			if m.stats != nil {
				m.viewport.SetContent(m.renderContent())
			}
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// View renders the model
func (m StatsViewModel) View() string {
	if m.stats == nil {
		return m.styles.Empty.Render("No statistics available")
	}

	header := m.renderHeader()
	content := m.viewport.View()
	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

// renderHeader renders the stats header
func (m StatsViewModel) renderHeader() string {
	icon := lipgloss.NewStyle().Foreground(AccentColor).Render("★")
	title := m.styles.SessionTitle.Render("Statistics")
	return m.styles.SessionHeader.Width(m.width - 4).Render(icon + "  " + title)
}

// renderFooter renders the footer with scroll info
func (m StatsViewModel) renderFooter() string {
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

// renderContent renders all statistics
func (m StatsViewModel) renderContent() string {
	if m.stats == nil {
		return m.styles.Empty.Render("No statistics available")
	}

	var sections []string

	sections = append(sections, m.renderOverviewSection())
	sections = append(sections, m.renderProviderSection())
	sections = append(sections, m.renderActivitySection())
	sections = append(sections, m.renderProjectsSection())
	sections = append(sections, m.renderDateRangeSection())

	return strings.Join(sections, "\n\n")
}

// renderOverviewSection renders the overview statistics
func (m StatsViewModel) renderOverviewSection() string {
	var b strings.Builder

	b.WriteString(m.styles.StatTitle.Render("Overview"))
	b.WriteString("\n\n")

	// Overview cards
	sessionsCard := m.renderStatCard("Sessions", fmt.Sprintf("%d", m.stats.TotalSessions), PrimaryColor)
	messagesCard := m.renderStatCard("Messages", fmt.Sprintf("%d", m.stats.TotalMessages), TertiaryColor)

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, sessionsCard, "  ", messagesCard))

	return b.String()
}

// renderStatCard renders a compact stat card
func (m StatsViewModel) renderStatCard(label, value string, color lipgloss.Color) string {
	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		Padding(0, 2).
		Width(20)

	labelStyle := lipgloss.NewStyle().Foreground(MutedColor)
	valueStyle := lipgloss.NewStyle().Bold(true).Foreground(color)

	content := labelStyle.Render(label) + "\n" + valueStyle.Render(value)
	return cardStyle.Render(content)
}

// renderProviderSection renders the sessions by provider with bar chart
func (m StatsViewModel) renderProviderSection() string {
	var b strings.Builder

	b.WriteString(m.styles.StatTitle.Render("Sessions by Provider"))
	b.WriteString("\n\n")

	if len(m.stats.SessionsByProvider) == 0 {
		b.WriteString(m.styles.Empty.Render("No provider data"))
		return b.String()
	}

	// Find max for scaling
	maxCount := 0
	for _, count := range m.stats.SessionsByProvider {
		if count > maxCount {
			maxCount = count
		}
	}

	barWidth := m.width - 35
	if barWidth < 20 {
		barWidth = 20
	}

	providerColors := map[model.Provider]lipgloss.Color{
		model.ProviderClaudeCode: PrimaryColor,
		model.ProviderOpenCode:   SecondaryColor,
	}

	providerNames := map[model.Provider]string{
		model.ProviderClaudeCode: "Claude Code",
		model.ProviderOpenCode:   "OpenCode",
	}

	// Sort providers for consistent output
	providers := make([]model.Provider, 0, len(m.stats.SessionsByProvider))
	for p := range m.stats.SessionsByProvider {
		providers = append(providers, p)
	}
	sort.Slice(providers, func(i, j int) bool {
		return string(providers[i]) < string(providers[j])
	})

	for _, provider := range providers {
		count := m.stats.SessionsByProvider[provider]
		name := providerNames[provider]
		if name == "" {
			name = string(provider)
		}

		// Calculate bar length
		barLen := 0
		if maxCount > 0 {
			barLen = (count * barWidth) / maxCount
		}
		if barLen < 1 && count > 0 {
			barLen = 1
		}

		// Build bar with filled + empty
		color := providerColors[provider]
		if color == "" {
			color = AccentColor
		}

		filled := lipgloss.NewStyle().Foreground(color).Render(strings.Repeat("█", barLen))
		empty := lipgloss.NewStyle().Foreground(SubtleColor).Render(strings.Repeat("░", barWidth-barLen))

		labelStyle := lipgloss.NewStyle().
			Width(14).
			Foreground(TextColor)

		countStyle := lipgloss.NewStyle().
			Width(6).
			Align(lipgloss.Right).
			Foreground(color).
			Bold(true)

		b.WriteString("  " + labelStyle.Render(name) + " " + filled + empty + " " + countStyle.Render(fmt.Sprintf("%d", count)))
		b.WriteString("\n")
	}

	return strings.TrimRight(b.String(), "\n")
}

// renderActivitySection renders the activity timeline for last 7 days
func (m StatsViewModel) renderActivitySection() string {
	var b strings.Builder

	b.WriteString(m.styles.StatTitle.Render("Activity (Last 7 Days)"))
	b.WriteString("\n\n")

	if len(m.activity) == 0 {
		b.WriteString(m.styles.Empty.Render("No activity data"))
		return b.String()
	}

	// Find max for scaling
	maxCount := 0
	for _, a := range m.activity {
		if a.Count > maxCount {
			maxCount = a.Count
		}
	}

	barWidth := m.width - 25
	if barWidth < 20 {
		barWidth = 20
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	for _, a := range m.activity {
		dateStr := a.Date.Format("Mon 01/02")

		// Calculate bar length
		barLen := 0
		if maxCount > 0 {
			barLen = (a.Count * barWidth) / maxCount
		}
		if barLen < 1 && a.Count > 0 {
			barLen = 1
		}

		filled := lipgloss.NewStyle().Foreground(TertiaryColor).Render(strings.Repeat("█", barLen))
		empty := lipgloss.NewStyle().Foreground(SubtleColor).Render(strings.Repeat("░", barWidth-barLen))

		// Highlight today
		labelStyle := lipgloss.NewStyle().Width(12).Foreground(TextColor)
		if a.Date.Equal(today) {
			labelStyle = labelStyle.Foreground(TertiaryColor).Bold(true)
		}

		countStyle := lipgloss.NewStyle().
			Width(4).
			Align(lipgloss.Right).
			Foreground(MutedColor)

		b.WriteString("  " + labelStyle.Render(dateStr) + " " + filled + empty)
		if a.Count > 0 {
			b.WriteString(" " + countStyle.Render(fmt.Sprintf("%d", a.Count)))
		} else {
			b.WriteString("     ")
		}
		b.WriteString("\n")
	}

	return strings.TrimRight(b.String(), "\n")
}

// renderProjectsSection renders the top 10 projects by session count
func (m StatsViewModel) renderProjectsSection() string {
	var b strings.Builder

	b.WriteString(m.styles.StatTitle.Render("Top Projects"))
	b.WriteString("\n\n")

	if len(m.stats.SessionsByProject) == 0 {
		b.WriteString(m.styles.Empty.Render("No project data"))
		return b.String()
	}

	// Sort projects by count (descending)
	type projectCount struct {
		name  string
		count int
	}
	projects := make([]projectCount, 0, len(m.stats.SessionsByProject))
	for name, count := range m.stats.SessionsByProject {
		projects = append(projects, projectCount{name, count})
	}
	sort.Slice(projects, func(i, j int) bool {
		return projects[i].count > projects[j].count
	})

	// Take top 10
	if len(projects) > 10 {
		projects = projects[:10]
	}

	// Find max for scaling
	maxCount := 0
	if len(projects) > 0 {
		maxCount = projects[0].count
	}

	barWidth := m.width - 35
	if barWidth < 15 {
		barWidth = 15
	}

	for i, p := range projects {
		// Truncate long project names
		name := p.name
		if name == "" {
			name = "(unnamed)"
		}
		if len(name) > 18 {
			name = name[:15] + "..."
		}

		// Calculate bar length
		barLen := 0
		if maxCount > 0 {
			barLen = (p.count * barWidth) / maxCount
		}
		if barLen < 1 && p.count > 0 {
			barLen = 1
		}

		filled := lipgloss.NewStyle().Foreground(SecondaryColor).Render(strings.Repeat("█", barLen))
		empty := lipgloss.NewStyle().Foreground(SubtleColor).Render(strings.Repeat("░", barWidth-barLen))

		rankStyle := lipgloss.NewStyle().
			Width(3).
			Foreground(DimColor)

		labelStyle := lipgloss.NewStyle().
			Width(18).
			Foreground(TextColor)

		countStyle := lipgloss.NewStyle().
			Width(5).
			Align(lipgloss.Right).
			Foreground(MutedColor)

		b.WriteString("  " + rankStyle.Render(fmt.Sprintf("%d.", i+1)))
		b.WriteString(" " + labelStyle.Render(name))
		b.WriteString(" " + filled + empty)
		b.WriteString(" " + countStyle.Render(fmt.Sprintf("%d", p.count)))
		b.WriteString("\n")
	}

	return strings.TrimRight(b.String(), "\n")
}

// renderDateRangeSection renders the oldest and newest session dates
func (m StatsViewModel) renderDateRangeSection() string {
	var b strings.Builder

	b.WriteString(m.styles.StatTitle.Render("Date Range"))
	b.WriteString("\n\n")

	// Oldest session
	oldestStr := "N/A"
	if !m.stats.OldestSession.IsZero() {
		oldestStr = m.stats.OldestSession.Format("2006-01-02 15:04")
		daysAgo := int(time.Since(m.stats.OldestSession).Hours() / 24)
		if daysAgo == 0 {
			oldestStr += "  (today)"
		} else if daysAgo == 1 {
			oldestStr += "  (1 day ago)"
		} else {
			oldestStr += fmt.Sprintf("  (%d days ago)", daysAgo)
		}
	}
	b.WriteString("  " + m.styles.StatLabel.Render("First Session") + m.styles.StatValue.Render(oldestStr))
	b.WriteString("\n")

	// Newest session
	newestStr := "N/A"
	if !m.stats.NewestSession.IsZero() {
		newestStr = m.stats.NewestSession.Format("2006-01-02 15:04")
		hoursAgo := int(time.Since(m.stats.NewestSession).Hours())
		if hoursAgo == 0 {
			newestStr += "  (< 1 hour ago)"
		} else if hoursAgo < 24 {
			newestStr += fmt.Sprintf("  (%d hours ago)", hoursAgo)
		} else {
			daysAgo := hoursAgo / 24
			if daysAgo == 1 {
				newestStr += "  (1 day ago)"
			} else {
				newestStr += fmt.Sprintf("  (%d days ago)", daysAgo)
			}
		}
	}
	b.WriteString("  " + m.styles.StatLabel.Render("Last Session") + m.styles.StatValue.Render(newestStr))

	return b.String()
}

// SetStats updates the statistics being displayed
func (m *StatsViewModel) SetStats(stats *model.Stats, activity []ActivityData) {
	m.stats = stats
	m.activity = activity
	if stats != nil {
		m.viewport.SetContent(m.renderContent())
		m.viewport.GotoTop()
	}
}

// SetSize updates the viewport size
func (m *StatsViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	headerHeight := 4
	footerHeight := 1
	m.viewport.Width = width - 4
	m.viewport.Height = height - headerHeight - footerHeight
	if m.stats != nil {
		m.viewport.SetContent(m.renderContent())
	}
}

// GetStats returns the current stats
func (m *StatsViewModel) GetStats() *model.Stats {
	return m.stats
}
