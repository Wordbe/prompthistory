package tui

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
)

// TopicSubScreen represents the current sub-screen within the topic view
type TopicSubScreen int

const (
	TopicSubScreenProjects TopicSubScreen = iota
	TopicSubScreenSessions
)

// TopicItem represents a project in the topics list
type TopicItem struct {
	Project       string
	SessionCount  int
	MessageCount  int
	LastActive    string // formatted date
	RecentTitles  []string
}

// FilterValue returns the value to filter on
func (i TopicItem) FilterValue() string { return i.Project }

// Title returns the project name
func (i TopicItem) Title() string {
	if i.Project == "" {
		return "(no project)"
	}
	return i.Project
}

// Description returns the project summary
func (i TopicItem) Description() string {
	return fmt.Sprintf("%d sessions, %d messages", i.SessionCount, i.MessageCount)
}

// TopicSessionItem wraps a session within the topic session list
type TopicSessionItem struct {
	Session model.Session
}

// FilterValue returns the value to filter on
func (i TopicSessionItem) FilterValue() string {
	return i.Session.Title + " " + i.Session.Project
}

// Title returns the session title
func (i TopicSessionItem) Title() string {
	title := i.Session.Title
	if title == "" {
		title = "(untitled)"
	}
	return title
}

// Description returns the session description
func (i TopicSessionItem) Description() string {
	return fmt.Sprintf("%d messages • %s", i.Session.MessageCount, formatRelativeTime(i.Session.UpdatedAt))
}

// TopicItemDelegate renders topic items
type TopicItemDelegate struct {
	Styles *Styles
}

// Height returns the height of a single item
func (d TopicItemDelegate) Height() int { return 4 }

// Spacing returns the spacing between items
func (d TopicItemDelegate) Spacing() int { return 0 }

// Update handles item-level key events
func (d TopicItemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// Render renders a single item
func (d TopicItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(TopicItem)
	if !ok {
		return
	}

	isSelected := index == m.Index()
	availWidth := m.Width()

	// Cursor and styling
	cursor := "  "
	titleStyle := d.Styles.TopicTitle
	metaStyle := d.Styles.TopicMeta
	previewStyle := d.Styles.PromptPreview
	if isSelected {
		cursor = lipgloss.NewStyle().Foreground(AccentColor).Render("▸ ")
		titleStyle = titleStyle.Foreground(PrimaryColor).Bold(true)
	}

	// Project name
	title := item.Title()
	maxTitleWidth := availWidth - 10
	if maxTitleWidth < 20 {
		maxTitleWidth = 20
	}
	if len(title) > maxTitleWidth {
		title = title[:maxTitleWidth-3] + "..."
	}

	// Stats line
	stats := fmt.Sprintf("%d sessions, %d messages • last active: %s",
		item.SessionCount, item.MessageCount, item.LastActive)

	// Recent titles preview
	var recentLine string
	if len(item.RecentTitles) > 0 {
		maxPreviewWidth := availWidth - 10
		if maxPreviewWidth < 20 {
			maxPreviewWidth = 20
		}
		recentLine = strings.Join(item.RecentTitles, " | ")
		if len(recentLine) > maxPreviewWidth {
			recentLine = recentLine[:maxPreviewWidth-3] + "..."
		}
	}

	// Line 1: cursor + project name
	fmt.Fprintf(w, "%s%s\n", cursor, titleStyle.Render(title))
	// Line 2: stats
	fmt.Fprintf(w, "     %s\n", metaStyle.Render(stats))
	// Line 3: recent titles
	if recentLine != "" {
		fmt.Fprintf(w, "     %s\n", previewStyle.Render(recentLine))
	} else {
		fmt.Fprint(w, "\n")
	}
	// Line 4: spacing
	fmt.Fprint(w, "")
}

// TopicSessionDelegate renders session items within a topic
type TopicSessionDelegate struct {
	Styles *Styles
}

// Height returns the height of a single item
func (d TopicSessionDelegate) Height() int { return 2 }

// Spacing returns the spacing between items
func (d TopicSessionDelegate) Spacing() int { return 1 }

// Update handles item-level key events
func (d TopicSessionDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// Render renders a single session item
func (d TopicSessionDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(TopicSessionItem)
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
	maxTitleWidth := availWidth - 12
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

	desc := item.Description()

	fmt.Fprintf(w, "%s%s %s\n", cursor, badge, titleStyle.Render(title))
	fmt.Fprintf(w, "     %s", descStyle.Render(desc))
}

// TopicViewModel represents the project-based topics view
type TopicViewModel struct {
	projectList    list.Model
	sessionList    list.Model
	sessions       []model.Session
	subScreen      TopicSubScreen
	selectedProject string
	styles         *Styles
	keys           KeyMap
	width          int
	height         int
	projectDelegate *TopicItemDelegate
	sessionDelegate *TopicSessionDelegate
}

// NewTopicViewModel creates a new topic view model
func NewTopicViewModel(sessions []model.Session, styles *Styles, keys KeyMap) TopicViewModel {
	projectDelegate := &TopicItemDelegate{Styles: styles}
	sessionDelegate := &TopicSessionDelegate{Styles: styles}

	projectItems := buildTopicItems(sessions)
	pl := list.New(projectItems, projectDelegate, 80, 20)
	pl.Title = "Topics (by Project)"
	pl.SetShowStatusBar(true)
	pl.SetFilteringEnabled(true)
	pl.Styles.Title = styles.HeaderTitle
	pl.Styles.TitleBar = lipgloss.NewStyle().Padding(0, 0, 1, 0)
	pl.SetShowHelp(false)

	sl := list.New(nil, sessionDelegate, 80, 20)
	sl.SetShowStatusBar(true)
	sl.SetFilteringEnabled(true)
	sl.Styles.Title = styles.HeaderTitle
	sl.Styles.TitleBar = lipgloss.NewStyle().Padding(0, 0, 1, 0)
	sl.SetShowHelp(false)

	return TopicViewModel{
		projectList:     pl,
		sessionList:     sl,
		sessions:        sessions,
		subScreen:       TopicSubScreenProjects,
		styles:          styles,
		keys:            keys,
		projectDelegate: projectDelegate,
		sessionDelegate: sessionDelegate,
	}
}

// buildTopicItems groups sessions by project and creates topic items
func buildTopicItems(sessions []model.Session) []list.Item {
	if len(sessions) == 0 {
		return nil
	}

	type projectData struct {
		project      string
		sessions     []model.Session
		messageCount int
	}

	groups := make(map[string]*projectData)
	for _, s := range sessions {
		project := s.Project
		if project == "" {
			project = "(no project)"
		}
		if _, exists := groups[project]; !exists {
			groups[project] = &projectData{project: project}
		}
		groups[project].sessions = append(groups[project].sessions, s)
		groups[project].messageCount += s.MessageCount
	}

	// Convert to sorted slice (by session count descending)
	projectList := make([]*projectData, 0, len(groups))
	for _, pd := range groups {
		projectList = append(projectList, pd)
	}
	sort.Slice(projectList, func(i, j int) bool {
		return len(projectList[i].sessions) > len(projectList[j].sessions)
	})

	var items []list.Item
	for _, pd := range projectList {
		// Sort sessions by time for recent titles
		sort.Slice(pd.sessions, func(i, j int) bool {
			return pd.sessions[i].UpdatedAt.After(pd.sessions[j].UpdatedAt)
		})

		// Last active date
		lastActive := ""
		if len(pd.sessions) > 0 {
			lastActive = pd.sessions[0].UpdatedAt.Format("2006-01-02")
		}

		// Get recent titles (up to 3)
		var recentTitles []string
		for i, s := range pd.sessions {
			if i >= 3 {
				break
			}
			title := s.Title
			if title == "" {
				title = "(untitled)"
			}
			if len(title) > 30 {
				title = title[:27] + "..."
			}
			recentTitles = append(recentTitles, title)
		}

		items = append(items, TopicItem{
			Project:      pd.project,
			SessionCount: len(pd.sessions),
			MessageCount: pd.messageCount,
			LastActive:   lastActive,
			RecentTitles: recentTitles,
		})
	}

	return items
}

// buildProjectSessionItems creates session items for a specific project
func buildProjectSessionItems(sessions []model.Session, project string) []list.Item {
	var filtered []model.Session
	for _, s := range sessions {
		p := s.Project
		if p == "" {
			p = "(no project)"
		}
		if p == project {
			filtered = append(filtered, s)
		}
	}

	// Sort by time descending
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].UpdatedAt.After(filtered[j].UpdatedAt)
	})

	items := make([]list.Item, len(filtered))
	for i, s := range filtered {
		items[i] = TopicSessionItem{Session: s}
	}
	return items
}

// Init initializes the model
func (m TopicViewModel) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m TopicViewModel) Update(msg tea.Msg) (TopicViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.projectList.SetSize(msg.Width-4, msg.Height-4)
		m.sessionList.SetSize(msg.Width-4, msg.Height-4)
	}

	var cmd tea.Cmd
	if m.subScreen == TopicSubScreenProjects {
		m.projectList, cmd = m.projectList.Update(msg)
	} else {
		m.sessionList, cmd = m.sessionList.Update(msg)
	}
	return m, cmd
}

// View renders the model
func (m TopicViewModel) View() string {
	if m.subScreen == TopicSubScreenSessions {
		return m.sessionList.View()
	}
	return m.projectList.View()
}

// SelectedTopic returns the currently selected topic, or nil
func (m TopicViewModel) SelectedTopic() *TopicItem {
	if item, ok := m.projectList.SelectedItem().(TopicItem); ok {
		return &item
	}
	return nil
}

// SelectedSession returns the currently selected session in the session sub-screen
func (m TopicViewModel) SelectedSession() *model.Session {
	if item, ok := m.sessionList.SelectedItem().(TopicSessionItem); ok {
		return &item.Session
	}
	return nil
}

// EnterProject drills into a project's session list
func (m *TopicViewModel) EnterProject(project string) {
	m.selectedProject = project
	m.subScreen = TopicSubScreenSessions

	title := project
	if len(title) > 40 {
		title = title[:37] + "..."
	}
	m.sessionList.Title = fmt.Sprintf("Sessions: %s", title)

	items := buildProjectSessionItems(m.sessions, project)
	m.sessionList.SetItems(items)
}

// GoBack returns to the project list from session list
// Returns true if navigation happened, false if already at project list
func (m *TopicViewModel) GoBack() bool {
	if m.subScreen == TopicSubScreenSessions {
		m.subScreen = TopicSubScreenProjects
		m.selectedProject = ""
		return true
	}
	return false
}

// SubScreen returns the current sub-screen
func (m TopicViewModel) SubScreen() TopicSubScreen {
	return m.subScreen
}

// SetSize updates the size of both lists
func (m *TopicViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.projectList.SetSize(width-4, height-4)
	m.sessionList.SetSize(width-4, height-4)
}

// UpdateSessions updates the sessions and rebuilds the project list
func (m *TopicViewModel) UpdateSessions(sessions []model.Session) {
	m.sessions = sessions
	items := buildTopicItems(sessions)
	m.projectList.SetItems(items)

	// If viewing a project's sessions, rebuild that too
	if m.subScreen == TopicSubScreenSessions && m.selectedProject != "" {
		sessionItems := buildProjectSessionItems(sessions, m.selectedProject)
		m.sessionList.SetItems(sessionItems)
	}
}
