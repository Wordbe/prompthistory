package tui

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
)

// DateGroupHeaderItem represents a date header in the daily prompts list
type DateGroupHeaderItem struct {
	Date  time.Time
	Count int
}

// FilterValue returns empty string (headers are not filterable)
func (i DateGroupHeaderItem) FilterValue() string { return "" }

// Title returns the formatted date string
func (i DateGroupHeaderItem) Title() string {
	return i.Date.Format("2006-01-02 Monday")
}

// Description returns the session count
func (i DateGroupHeaderItem) Description() string {
	if i.Count == 1 {
		return "1 session"
	}
	return fmt.Sprintf("%d sessions", i.Count)
}

// PromptItem wraps a session for the daily prompts list
type PromptItem struct {
	Session  model.Session
	Preview  string // first user prompt preview
	TimeStr  string // formatted time HH:MM
}

// FilterValue returns the value to filter on
func (i PromptItem) FilterValue() string {
	return i.Session.Title + " " + i.Session.Project + " " + i.Preview
}

// Title returns the session title
func (i PromptItem) Title() string {
	title := i.Session.Title
	if title == "" {
		title = i.Session.Project
	}
	if title == "" {
		title = "(untitled)"
	}
	return title
}

// Description returns the session description
func (i PromptItem) Description() string {
	return fmt.Sprintf("%d messages", i.Session.MessageCount)
}

// PromptItemDelegate is a custom delegate for rendering prompt items
type PromptItemDelegate struct {
	Styles *Styles
}

// Height returns the height of a single item
func (d PromptItemDelegate) Height() int { return 3 }

// Spacing returns the spacing between items
func (d PromptItemDelegate) Spacing() int { return 0 }

// Update handles item-level key events
func (d PromptItemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// Render renders a single item
func (d PromptItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	// Check if this is a date header
	if header, ok := listItem.(DateGroupHeaderItem); ok {
		d.renderDateHeader(w, m, index, header)
		return
	}

	item, ok := listItem.(PromptItem)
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

	// Time
	timeStr := item.TimeStr
	if timeStr == "" {
		timeStr = item.Session.UpdatedAt.Format("15:04")
	}

	// Title
	title := item.Title()
	maxTitleWidth := availWidth - 20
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
	previewStyle := d.Styles.PromptPreview
	if isSelected {
		cursor = lipgloss.NewStyle().Foreground(AccentColor).Render("▸ ")
		titleStyle = titleStyle.Foreground(PrimaryColor).Bold(true)
		descStyle = descStyle.Foreground(PrimaryColor)
	}

	// Preview text
	preview := item.Preview
	maxPreviewWidth := availWidth - 10
	if maxPreviewWidth < 20 {
		maxPreviewWidth = 20
	}
	if len(preview) > maxPreviewWidth {
		preview = preview[:maxPreviewWidth-3] + "..."
	}

	// Project info
	projectInfo := ""
	if item.Session.Project != "" {
		projectInfo = " " + descStyle.Render(item.Session.Project)
	}

	// Line 1: cursor + badge + time + title
	fmt.Fprintf(w, "   %s%s %s %s%s\n", cursor, badge, descStyle.Render(timeStr), titleStyle.Render(title), projectInfo)
	// Line 2: preview
	if preview != "" {
		fmt.Fprintf(w, "          %s\n", previewStyle.Render(preview))
	} else {
		fmt.Fprintf(w, "          %s\n", previewStyle.Render(descStyle.Render(item.Description())))
	}
	// Line 3: empty for spacing
	fmt.Fprint(w, "")
}

// renderDateHeader renders a date group header
func (d PromptItemDelegate) renderDateHeader(w io.Writer, m list.Model, index int, header DateGroupHeaderItem) {
	isSelected := index == m.Index()
	availWidth := m.Width()

	dateStr := header.Title()
	count := header.Description()

	headerStyle := d.Styles.DateHeader
	countStyle := d.Styles.GroupHeaderCount
	lineStyle := d.Styles.GroupLine

	if isSelected {
		headerStyle = headerStyle.Foreground(PrimaryColor)
	}

	prefix := fmt.Sprintf("  %s %s", dateStr, countStyle.Render("("+count+")"))
	prefixWidth := lipgloss.Width(prefix) + 1
	lineWidth := availWidth - prefixWidth - 2
	if lineWidth < 4 {
		lineWidth = 4
	}

	line := strings.Repeat("━", lineWidth)
	fmt.Fprintf(w, " %s %s\n", headerStyle.Render("  "+dateStr)+" "+countStyle.Render("("+count+")"), lineStyle.Render(line))
	fmt.Fprint(w, "\n")
	fmt.Fprint(w, "")
}

// PromptListModel represents the daily prompts list view
type PromptListModel struct {
	list     list.Model
	sessions []model.Session
	styles   *Styles
	keys     KeyMap
	width    int
	height   int
	delegate *PromptItemDelegate
}

// NewPromptListModel creates a new prompt list model
func NewPromptListModel(sessions []model.Session, styles *Styles, keys KeyMap) PromptListModel {
	delegate := &PromptItemDelegate{Styles: styles}

	items := buildDailyItems(sessions)

	l := list.New(items, delegate, 80, 20)
	l.Title = "Daily Prompts"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = styles.HeaderTitle
	l.Styles.TitleBar = lipgloss.NewStyle().Padding(0, 0, 1, 0)
	l.SetShowHelp(false)

	return PromptListModel{
		list:     l,
		sessions: sessions,
		styles:   styles,
		keys:     keys,
		delegate: delegate,
	}
}

// buildDailyItems groups sessions by date and creates list items
func buildDailyItems(sessions []model.Session) []list.Item {
	if len(sessions) == 0 {
		return nil
	}

	// Group sessions by date (YYYY-MM-DD)
	type dateKey struct {
		year  int
		month time.Month
		day   int
	}

	groups := make(map[dateKey][]model.Session)
	var dateOrder []dateKey

	for _, s := range sessions {
		t := s.UpdatedAt
		if t.IsZero() {
			t = s.CreatedAt
		}
		dk := dateKey{t.Year(), t.Month(), t.Day()}
		if _, exists := groups[dk]; !exists {
			dateOrder = append(dateOrder, dk)
		}
		groups[dk] = append(groups[dk], s)
	}

	// Sort dates descending (most recent first)
	sort.Slice(dateOrder, func(i, j int) bool {
		di := time.Date(dateOrder[i].year, dateOrder[i].month, dateOrder[i].day, 0, 0, 0, 0, time.Local)
		dj := time.Date(dateOrder[j].year, dateOrder[j].month, dateOrder[j].day, 0, 0, 0, 0, time.Local)
		return di.After(dj)
	})

	var items []list.Item
	for _, dk := range dateOrder {
		sessionsInGroup := groups[dk]
		date := time.Date(dk.year, dk.month, dk.day, 0, 0, 0, 0, time.Local)

		// Add date header
		items = append(items, DateGroupHeaderItem{
			Date:  date,
			Count: len(sessionsInGroup),
		})

		// Add sessions sorted by time descending within the day
		sort.Slice(sessionsInGroup, func(i, j int) bool {
			return sessionsInGroup[i].UpdatedAt.After(sessionsInGroup[j].UpdatedAt)
		})

		for _, s := range sessionsInGroup {
			t := s.UpdatedAt
			if t.IsZero() {
				t = s.CreatedAt
			}

			// Generate preview from title or summary
			preview := s.Summary
			if preview == "" && s.Title != "" {
				preview = s.Title
			}

			items = append(items, PromptItem{
				Session: s,
				Preview: preview,
				TimeStr: t.Format("15:04"),
			})
		}
	}

	return items
}

// Init initializes the model
func (m PromptListModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m PromptListModel) Update(msg tea.Msg) (PromptListModel, tea.Cmd) {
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
func (m PromptListModel) View() string {
	return m.list.View()
}

// SelectedSession returns the currently selected session, or nil
func (m PromptListModel) SelectedSession() *model.Session {
	if item, ok := m.list.SelectedItem().(PromptItem); ok {
		return &item.Session
	}
	return nil
}

// IsDateHeaderSelected returns true if the selected item is a date header
func (m PromptListModel) IsDateHeaderSelected() bool {
	_, ok := m.list.SelectedItem().(DateGroupHeaderItem)
	return ok
}

// SetSize updates the size of the list
func (m *PromptListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetSize(width-4, height-4)
}

// UpdateSessions updates the list of sessions
func (m *PromptListModel) UpdateSessions(sessions []model.Session) {
	m.sessions = sessions
	items := buildDailyItems(sessions)
	m.list.SetItems(items)
}
