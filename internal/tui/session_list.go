package tui

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
)

// TimePeriod represents a grouping category for sessions
type TimePeriod int

const (
	PeriodToday TimePeriod = iota
	PeriodYesterday
	PeriodThisWeek
	PeriodThisMonth
	PeriodOlder
)

// String returns the display name for the time period
func (p TimePeriod) String() string {
	switch p {
	case PeriodToday:
		return "Today"
	case PeriodYesterday:
		return "Yesterday"
	case PeriodThisWeek:
		return "This Week"
	case PeriodThisMonth:
		return "This Month"
	case PeriodOlder:
		return "Older"
	default:
		return "Unknown"
	}
}

// periodIcon returns a subtle icon for each time period
func periodIcon(p TimePeriod) string {
	switch p {
	case PeriodToday:
		return "●"
	case PeriodYesterday:
		return "○"
	case PeriodThisWeek:
		return "◆"
	case PeriodThisMonth:
		return "◇"
	case PeriodOlder:
		return "·"
	default:
		return " "
	}
}

// getTimePeriod determines which time period a given time falls into
func getTimePeriod(t time.Time) TimePeriod {
	if t.IsZero() {
		return PeriodOlder
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterday := today.AddDate(0, 0, -1)
	weekStart := today.AddDate(0, 0, -int(today.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	switch {
	case !t.Before(today):
		return PeriodToday
	case !t.Before(yesterday):
		return PeriodYesterday
	case !t.Before(weekStart):
		return PeriodThisWeek
	case !t.Before(monthStart):
		return PeriodThisMonth
	default:
		return PeriodOlder
	}
}

// GroupHeaderItem represents a section header in the list
type GroupHeaderItem struct {
	Period TimePeriod
	Count  int
}

// FilterValue returns the value to filter on (empty for headers)
func (i GroupHeaderItem) FilterValue() string {
	return ""
}

// Title returns the title of the group header
func (i GroupHeaderItem) Title() string {
	return i.Period.String()
}

// Description returns the description of the group header
func (i GroupHeaderItem) Description() string {
	if i.Count == 1 {
		return "1 session"
	}
	return fmt.Sprintf("%d sessions", i.Count)
}

// SessionItem wraps a session for the list component
type SessionItem struct {
	Session model.Session
}

// FilterValue returns the value to filter on
func (i SessionItem) FilterValue() string {
	return i.Session.Title + " " + i.Session.Project
}

// Title returns the title of the session
func (i SessionItem) Title() string {
	title := i.Session.Title
	if title == "" {
		title = i.Session.Project
	}
	if title == "" {
		title = "(untitled)"
	}
	return title
}

// Description returns the description of the session
func (i SessionItem) Description() string {
	return fmt.Sprintf("%d messages • %s", i.Session.MessageCount, formatRelativeTime(i.Session.UpdatedAt))
}

// SessionItemDelegate is a custom delegate for rendering session items
type SessionItemDelegate struct {
	Styles       *Styles
	GroupingMode bool
}

// Height returns the height of a single item
func (d SessionItemDelegate) Height() int { return 2 }

// Spacing returns the spacing between items
func (d SessionItemDelegate) Spacing() int { return 1 }

// Update handles item-level key events
func (d SessionItemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// Render renders a single item
func (d SessionItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	// Check if this is a group header
	if header, ok := listItem.(GroupHeaderItem); ok {
		d.renderGroupHeader(w, m, index, header)
		return
	}

	item, ok := listItem.(SessionItem)
	if !ok {
		return
	}

	isSelected := index == m.Index()
	availWidth := m.Width()

	// Provider badge
	providerBadge := "CC"
	badgeStyle := d.Styles.ProviderBadgeCC
	if item.Session.Provider == model.ProviderOpenCode {
		providerBadge = "OC"
		badgeStyle = d.Styles.ProviderBadgeOC
	}
	badge := badgeStyle.Render(providerBadge)

	// Title
	title := item.Title()
	maxTitleWidth := availWidth - 12 // badge + cursor + padding
	if d.GroupingMode {
		maxTitleWidth -= 3 // extra indent
	}
	if maxTitleWidth < 20 {
		maxTitleWidth = 20
	}
	if len(title) > maxTitleWidth {
		title = title[:maxTitleWidth-3] + "..."
	}

	// Cursor and styling
	cursor := "  "
	titleStyle := d.Styles.ListTitle
	descStyle := d.Styles.ListDesc
	if isSelected {
		cursor = lipgloss.NewStyle().Foreground(AccentColor).Render("▸ ")
		titleStyle = titleStyle.Foreground(PrimaryColor).Bold(true)
		descStyle = descStyle.Foreground(PrimaryColor)
	}

	// Description
	desc := item.Description()

	// Render with indent for grouped mode
	indent := ""
	if d.GroupingMode {
		indent = "   "
	}
	fmt.Fprintf(w, "%s%s%s %s\n", indent, cursor, badge, titleStyle.Render(title))
	fmt.Fprintf(w, "%s     %s", indent, descStyle.Render(desc))
}

// renderGroupHeader renders a group header item
func (d SessionItemDelegate) renderGroupHeader(w io.Writer, m list.Model, index int, header GroupHeaderItem) {
	isSelected := index == m.Index()
	availWidth := m.Width()

	icon := periodIcon(header.Period)
	title := header.Title()
	count := header.Description()

	headerStyle := d.Styles.GroupHeader
	countStyle := d.Styles.GroupHeaderCount
	lineStyle := d.Styles.GroupLine

	if isSelected {
		headerStyle = headerStyle.Foreground(PrimaryColor)
	}

	// Build: "● Today (3) ━━━━━━━━━━━━"
	prefix := fmt.Sprintf("%s %s %s", icon, title, countStyle.Render("("+count+")"))
	prefixWidth := lipgloss.Width(prefix) + 1
	lineWidth := availWidth - prefixWidth - 2
	if lineWidth < 4 {
		lineWidth = 4
	}

	line := strings.Repeat("━", lineWidth)
	fmt.Fprintf(w, " %s %s\n", headerStyle.Render(fmt.Sprintf("%s %s", icon, title))+" "+countStyle.Render("("+count+")"), lineStyle.Render(line))
	fmt.Fprint(w, "")
}

// SessionListModel represents the session list view
type SessionListModel struct {
	list         list.Model
	sessions     []model.Session
	styles       *Styles
	keys         KeyMap
	width        int
	height       int
	groupingMode bool
	delegate     *SessionItemDelegate
}

// NewSessionListModel creates a new session list model
func NewSessionListModel(sessions []model.Session, styles *Styles, keys KeyMap) SessionListModel {
	delegate := &SessionItemDelegate{Styles: styles, GroupingMode: true}

	items := buildGroupedItems(sessions)

	l := list.New(items, delegate, 80, 20)
	l.Title = "Sessions"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = styles.HeaderTitle
	l.Styles.TitleBar = lipgloss.NewStyle().Padding(0, 0, 1, 0)
	l.SetShowHelp(false)

	return SessionListModel{
		list:         l,
		sessions:     sessions,
		styles:       styles,
		keys:         keys,
		groupingMode: true,
		delegate:     delegate,
	}
}

// buildGroupedItems creates list items with group headers inserted
func buildGroupedItems(sessions []model.Session) []list.Item {
	if len(sessions) == 0 {
		return nil
	}

	// Group sessions by time period
	groups := make(map[TimePeriod][]model.Session)
	for _, s := range sessions {
		period := getTimePeriod(s.UpdatedAt)
		groups[period] = append(groups[period], s)
	}

	// Build items list with headers
	var items []list.Item
	periods := []TimePeriod{PeriodToday, PeriodYesterday, PeriodThisWeek, PeriodThisMonth, PeriodOlder}

	for _, period := range periods {
		sessionsInGroup := groups[period]
		if len(sessionsInGroup) == 0 {
			continue
		}

		// Add group header
		items = append(items, GroupHeaderItem{
			Period: period,
			Count:  len(sessionsInGroup),
		})

		// Add sessions in this group
		for _, s := range sessionsInGroup {
			items = append(items, SessionItem{Session: s})
		}
	}

	return items
}

// buildFlatItems creates list items without grouping
func buildFlatItems(sessions []model.Session) []list.Item {
	items := make([]list.Item, len(sessions))
	for i, s := range sessions {
		items[i] = SessionItem{Session: s}
	}
	return items
}

// Init initializes the model
func (m SessionListModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m SessionListModel) Update(msg tea.Msg) (SessionListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width-4, msg.Height-4)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View renders the model
func (m SessionListModel) View() string {
	return m.list.View()
}

// SelectedSession returns the currently selected session
// Returns nil if a group header is selected or nothing is selected
func (m SessionListModel) SelectedSession() *model.Session {
	if item, ok := m.list.SelectedItem().(SessionItem); ok {
		return &item.Session
	}
	return nil
}

// IsGroupHeaderSelected returns true if the currently selected item is a group header
func (m SessionListModel) IsGroupHeaderSelected() bool {
	_, ok := m.list.SelectedItem().(GroupHeaderItem)
	return ok
}

// SetSize updates the size of the list
func (m *SessionListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width-4, height-4)
}

// UpdateSessions updates the list of sessions
func (m *SessionListModel) UpdateSessions(sessions []model.Session) {
	m.sessions = sessions
	m.rebuildItems()
}

// SetGroupingMode enables or disables grouping mode
func (m *SessionListModel) SetGroupingMode(enabled bool) {
	if m.groupingMode == enabled {
		return
	}
	m.groupingMode = enabled
	m.delegate.GroupingMode = enabled
	m.rebuildItems()
}

// ToggleGroupingMode toggles the grouping mode on/off
func (m *SessionListModel) ToggleGroupingMode() {
	m.SetGroupingMode(!m.groupingMode)
}

// IsGroupingEnabled returns whether grouping mode is currently enabled
func (m *SessionListModel) IsGroupingEnabled() bool {
	return m.groupingMode
}

// rebuildItems rebuilds the list items based on current grouping mode
func (m *SessionListModel) rebuildItems() {
	var items []list.Item
	if m.groupingMode {
		items = buildGroupedItems(m.sessions)
	} else {
		items = buildFlatItems(m.sessions)
	}
	m.list.SetItems(items)
}

// formatRelativeTime formats a time relative to now
func formatRelativeTime(t time.Time) string {
	if t.IsZero() {
		return "unknown"
	}

	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		mins := int(diff.Minutes())
		if mins == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", mins)
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case diff < 7*24*time.Hour:
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "yesterday"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("2006-01-02")
	}
}
