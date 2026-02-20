package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
	"github.com/anthropics/prompthistory/internal/provider"
)

// Screen represents the current screen
type Screen int

const (
	ScreenList    Screen = iota
	ScreenView
	ScreenSearch
	ScreenStats
	ScreenPrompts
	ScreenTopics
	ScreenHelp
)

// App is the main TUI application model
type App struct {
	registry *provider.Registry
	styles   *Styles
	keys     KeyMap

	screen      Screen
	prevScreen  Screen
	sessionList SessionListModel
	sessionView SessionViewModel
	search      SearchModel
	stats       StatsViewModel
	promptList  PromptListModel
	topicView   TopicViewModel

	// Cached data for stats
	allSessions []model.Session

	width  int
	height int

	loading    bool
	loadingMsg string
	err        error
}

// sessionsLoadedMsg is sent when sessions are loaded
type sessionsLoadedMsg struct {
	sessions []model.Session
	err      error
}

// sessionLoadedMsg is sent when a single session is loaded
type sessionLoadedMsg struct {
	session *model.SessionWithMessages
	err     error
}

// searchResultsMsg is sent when search results are ready
type searchResultsMsg struct {
	results []model.SearchResult
	err     error
}

// statsLoadedMsg is sent when stats are calculated
type statsLoadedMsg struct {
	stats    *model.Stats
	activity []ActivityData
	err      error
}

// NewApp creates a new TUI application
func NewApp(registry *provider.Registry) *App {
	styles := DefaultStyles()
	keys := DefaultKeyMap()

	return &App{
		registry:    registry,
		styles:      styles,
		keys:        keys,
		screen:      ScreenList,
		sessionList: NewSessionListModel(nil, styles, keys),
		sessionView: NewSessionViewModel(nil, styles, keys),
		search:      NewSearchModel(styles, keys),
		stats:       NewStatsViewModel(styles, keys),
		promptList:  NewPromptListModel(nil, styles, keys),
		topicView:   NewTopicViewModel(nil, styles, keys),
		loading:     true,
		loadingMsg:  "Loading sessions...",
	}
}

// Init initializes the application
func (a App) Init() tea.Cmd {
	return tea.Batch(
		loadSessions(a.registry),
	)
}

// loadSessions loads sessions from the registry
func loadSessions(registry *provider.Registry) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		sessions, err := registry.ListAllSessions(ctx)
		return sessionsLoadedMsg{sessions: sessions, err: err}
	}
}

// loadSession loads a single session
func loadSession(registry *provider.Registry, sessionID string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		session, err := registry.GetSessionFromAny(ctx, sessionID)
		return sessionLoadedMsg{session: session, err: err}
	}
}

// searchSessions searches for sessions
func searchSessions(registry *provider.Registry, query string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		results, err := registry.SearchAll(ctx, query)
		return searchResultsMsg{results: results, err: err}
	}
}

// calculateStats calculates statistics from sessions
func calculateStats(sessions []model.Session) tea.Cmd {
	return func() tea.Msg {
		stats := &model.Stats{
			SessionsByProvider: make(map[model.Provider]int),
			SessionsByProject:  make(map[string]int),
		}

		stats.TotalSessions = len(sessions)

		for _, s := range sessions {
			stats.TotalMessages += s.MessageCount
			stats.SessionsByProvider[s.Provider]++
			if s.Project != "" {
				stats.SessionsByProject[s.Project]++
			}

			if stats.OldestSession.IsZero() || s.CreatedAt.Before(stats.OldestSession) {
				stats.OldestSession = s.CreatedAt
			}
			if stats.NewestSession.IsZero() || s.UpdatedAt.After(stats.NewestSession) {
				stats.NewestSession = s.UpdatedAt
			}
		}

		// Calculate activity for last 7 days
		activity := make([]ActivityData, 7)
		now := time.Now()
		for i := 6; i >= 0; i-- {
			day := now.AddDate(0, 0, -i)
			dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
			dayEnd := dayStart.AddDate(0, 0, 1)

			count := 0
			for _, s := range sessions {
				if !s.UpdatedAt.Before(dayStart) && s.UpdatedAt.Before(dayEnd) {
					count++
				}
			}
			activity[6-i] = ActivityData{Date: dayStart, Count: count}
		}

		return statsLoadedMsg{stats: stats, activity: activity}
	}
}

// Update handles messages
func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.sessionList.SetSize(msg.Width, msg.Height-3)
		a.sessionView.SetSize(msg.Width, msg.Height-3)
		a.search.SetSize(msg.Width, msg.Height-3)
		a.stats.SetSize(msg.Width, msg.Height-3)
		a.promptList.SetSize(msg.Width, msg.Height-3)
		a.topicView.SetSize(msg.Width, msg.Height-3)

	case tea.KeyMsg:
		// Global key handling
		switch {
		case msg.String() == "ctrl+c":
			return a, tea.Quit

		case msg.String() == "q":
			if a.screen == ScreenList {
				return a, tea.Quit
			}
			// Go back from other screens
			a.screen = ScreenList
			return a, nil

		case msg.String() == "esc":
			if a.screen == ScreenView || a.screen == ScreenStats || a.screen == ScreenPrompts {
				a.screen = ScreenList
				return a, nil
			}
			if a.screen == ScreenTopics {
				// Try going back within topic view first
				if !a.topicView.GoBack() {
					a.screen = ScreenList
				}
				return a, nil
			}
			// Search Esc handling is done in search.Update()
			if a.screen == ScreenHelp {
				a.screen = a.prevScreen
				return a, nil
			}

		case msg.String() == "/":
			if a.screen == ScreenList {
				a.screen = ScreenSearch
				a.search.Reset()
				return a, a.search.Focus()
			}

		case msg.String() == "?":
			if a.screen != ScreenHelp {
				a.prevScreen = a.screen
				a.screen = ScreenHelp
				return a, nil
			}

		case msg.String() == "s":
			if a.screen == ScreenList {
				a.screen = ScreenStats
				a.loading = true
				a.loadingMsg = "Calculating statistics..."
				return a, calculateStats(a.allSessions)
			}

		case msg.String() == "g":
			if a.screen == ScreenList {
				a.sessionList.ToggleGroupingMode()
				return a, nil
			}

		case msg.String() == "p":
			if a.screen == ScreenList {
				a.promptList.UpdateSessions(a.allSessions)
				a.screen = ScreenPrompts
				return a, nil
			}

		case msg.String() == "t":
			if a.screen == ScreenList {
				a.topicView.UpdateSessions(a.allSessions)
				a.screen = ScreenTopics
				return a, nil
			}

		case msg.String() == "r":
			if a.screen == ScreenList {
				a.loading = true
				a.loadingMsg = "Refreshing..."
				return a, loadSessions(a.registry)
			}

		case msg.Type == tea.KeyEnter:
			switch a.screen {
			case ScreenList:
				// Skip group headers
				if a.sessionList.IsGroupHeaderSelected() {
					return a, nil
				}
				if selected := a.sessionList.SelectedSession(); selected != nil {
					a.loading = true
					a.loadingMsg = "Loading session..."
					return a, loadSession(a.registry, selected.ID)
				}
			case ScreenPrompts:
				if a.promptList.IsDateHeaderSelected() {
					return a, nil
				}
				if selected := a.promptList.SelectedSession(); selected != nil {
					a.loading = true
					a.loadingMsg = "Loading session..."
					return a, loadSession(a.registry, selected.ID)
				}
			case ScreenTopics:
				if a.topicView.SubScreen() == TopicSubScreenProjects {
					if topic := a.topicView.SelectedTopic(); topic != nil {
						a.topicView.EnterProject(topic.Project)
						return a, nil
					}
				} else {
					if selected := a.topicView.SelectedSession(); selected != nil {
						a.loading = true
						a.loadingMsg = "Loading session..."
						return a, loadSession(a.registry, selected.ID)
					}
				}
			case ScreenSearch:
				if !a.search.IsFocused() {
					// In results mode, open selected session
					if result := a.search.SelectedResult(); result != nil {
						sessionID := result.SessionID
						if sessionID == "" {
							sessionID = result.Session.ID
						}
						if sessionID != "" {
							a.loading = true
							a.loadingMsg = "Loading session..."
							return a, loadSession(a.registry, sessionID)
						}
					}
				} else {
					// Submit search query
					query := a.search.Query()
					if query != "" {
						a.loading = true
						a.loadingMsg = "Searching..."
						return a, searchSessions(a.registry, query)
					}
				}
			}
		}

	case sessionsLoadedMsg:
		a.loading = false
		if msg.err != nil {
			a.err = msg.err
		} else {
			a.allSessions = msg.sessions
			a.sessionList.UpdateSessions(msg.sessions)
			a.promptList.UpdateSessions(msg.sessions)
			a.topicView.UpdateSessions(msg.sessions)
		}

	case sessionLoadedMsg:
		a.loading = false
		if msg.err != nil {
			a.err = msg.err
		} else if msg.session != nil {
			a.sessionView.SetSession(msg.session)
			a.screen = ScreenView
		}

	case searchResultsMsg:
		a.loading = false
		if msg.err != nil {
			a.err = msg.err
		} else {
			a.search.SetResults(msg.results)
		}

	case statsLoadedMsg:
		a.loading = false
		if msg.err != nil {
			a.err = msg.err
		} else {
			a.stats.SetStats(msg.stats, msg.activity)
		}
	}

	// Update current screen
	var cmd tea.Cmd
	switch a.screen {
	case ScreenList:
		a.sessionList, cmd = a.sessionList.Update(msg)
		cmds = append(cmds, cmd)
	case ScreenView:
		a.sessionView, cmd = a.sessionView.Update(msg)
		cmds = append(cmds, cmd)
	case ScreenSearch:
		a.search, cmd = a.search.Update(msg)
		cmds = append(cmds, cmd)
		// Check if search was cancelled
		if a.search.IsCancelled() {
			a.screen = ScreenList
			a.search.Reset()
		}
	case ScreenStats:
		a.stats, cmd = a.stats.Update(msg)
		cmds = append(cmds, cmd)
	case ScreenPrompts:
		a.promptList, cmd = a.promptList.Update(msg)
		cmds = append(cmds, cmd)
	case ScreenTopics:
		a.topicView, cmd = a.topicView.Update(msg)
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

// View renders the application
func (a App) View() string {
	if a.loading {
		loadingStyle := lipgloss.NewStyle().
			Foreground(PrimaryColor).
			Padding(2, 4)
		spinner := lipgloss.NewStyle().Foreground(AccentColor).Render("◆")
		return loadingStyle.Render(spinner + "  " + a.loadingMsg)
	}

	if a.err != nil {
		errStyle := lipgloss.NewStyle().
			Foreground(ErrorColor).
			Bold(true).
			Padding(2, 4)
		icon := lipgloss.NewStyle().Foreground(ErrorColor).Render("✗")
		return errStyle.Render(fmt.Sprintf("%s  Error: %v\n\n   Press any key to continue...", icon, a.err))
	}

	var content string
	switch a.screen {
	case ScreenList:
		content = a.sessionList.View()
	case ScreenView:
		content = a.sessionView.View()
	case ScreenSearch:
		content = a.search.View()
	case ScreenStats:
		content = a.stats.View()
	case ScreenPrompts:
		content = a.promptList.View()
	case ScreenTopics:
		content = a.topicView.View()
	case ScreenHelp:
		content = a.renderHelp()
	}

	statusBar := a.renderStatusBar()

	return a.styles.App.Render(content + "\n" + statusBar)
}

// renderStatusBar renders the bottom status bar with segmented design
func (a App) renderStatusBar() string {
	var modeName string
	var helpHints string

	switch a.screen {
	case ScreenList:
		modeName = "LIST"
		groupIcon := "○"
		if a.sessionList.IsGroupingEnabled() {
			groupIcon = "●"
		}
		helpHints = fmt.Sprintf("↑↓ navigate  •  Enter open  •  / search  •  s stats  •  p prompts  •  t topics  •  g group %s  •  ? help", groupIcon)
	case ScreenView:
		modeName = "VIEW"
		helpHints = "j/k scroll  •  Esc back  •  ? help"
	case ScreenSearch:
		modeName = "SEARCH"
		helpHints = "Tab switch  •  Enter submit  •  Esc cancel  •  Ctrl+U clear"
	case ScreenStats:
		modeName = "STATS"
		helpHints = "j/k scroll  •  Esc back  •  ? help"
	case ScreenPrompts:
		modeName = "PROMPTS"
		helpHints = "↑↓ navigate  •  Enter open  •  Esc back  •  ? help"
	case ScreenTopics:
		modeName = "TOPICS"
		if a.topicView.SubScreen() == TopicSubScreenSessions {
			helpHints = "↑↓ navigate  •  Enter open  •  Esc back"
		} else {
			helpHints = "↑↓ navigate  •  Enter drill down  •  Esc back  •  ? help"
		}
	case ScreenHelp:
		modeName = "HELP"
		helpHints = "Esc or ? to close"
	}

	modeTag := a.styles.StatusKey.Render(modeName)
	help := a.styles.StatusBarHelp.Render(helpHints)

	// Right side info
	var rightInfo string
	if a.screen == ScreenList && len(a.allSessions) > 0 {
		rightInfo = a.styles.StatusInfo.Render(fmt.Sprintf(" %d sessions ", len(a.allSessions)))
	}

	// Calculate gap to fill
	usedWidth := lipgloss.Width(modeTag) + lipgloss.Width(help) + lipgloss.Width(rightInfo)
	gap := a.width - usedWidth - 6
	if gap < 0 {
		gap = 0
	}
	filler := a.styles.StatusText.Render(strings.Repeat(" ", gap))

	bar := lipgloss.JoinHorizontal(lipgloss.Top, modeTag, help, filler, rightInfo)
	return a.styles.StatusBar.Width(a.width - 4).Render(bar)
}

// renderHelp renders the help screen
func (a App) renderHelp() string {
	var b strings.Builder

	// Title
	icon := lipgloss.NewStyle().Foreground(AccentColor).Render("?")
	title := a.styles.HeaderTitle.Render("Keyboard Shortcuts")
	b.WriteString(icon + "  " + title)
	b.WriteString("\n\n")

	sections := []struct {
		title string
		items []struct{ key, desc string }
	}{
		{
			title: "Navigation",
			items: []struct{ key, desc string }{
				{"↑ / k", "Move up"},
				{"↓ / j", "Move down"},
				{"PgUp / Ctrl+U", "Page up"},
				{"PgDn / Ctrl+D", "Page down"},
				{"g / Home", "Go to top"},
				{"G / End", "Go to bottom"},
			},
		},
		{
			title: "Session List",
			items: []struct{ key, desc string }{
				{"Enter", "Open selected session"},
				{"/", "Search sessions"},
				{"s", "View statistics"},
				{"p", "Daily prompts view"},
				{"t", "Topics (by project)"},
				{"g", "Toggle date grouping"},
				{"r", "Refresh"},
				{"q", "Quit"},
			},
		},
		{
			title: "Search Mode",
			items: []struct{ key, desc string }{
				{"Enter", "Submit query / Select result"},
				{"Tab", "Switch input / results focus"},
				{"Ctrl+U", "Clear search input"},
				{"Esc", "Cancel and go back"},
			},
		},
		{
			title: "General",
			items: []struct{ key, desc string }{
				{"?", "Toggle this help"},
				{"Esc", "Go back"},
				{"Ctrl+C", "Force quit"},
			},
		},
	}

	for _, section := range sections {
		b.WriteString(a.styles.HelpSection.Render(section.title))
		b.WriteString("\n")

		for _, item := range section.items {
			key := a.styles.HelpKey.Width(16).Render(item.key)
			desc := a.styles.HelpDesc.Render(item.desc)
			b.WriteString(fmt.Sprintf("   %s  %s\n", key, desc))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func formatHelp(styles *Styles, key, desc string) string {
	return fmt.Sprintf("  %s  %s\n",
		styles.HelpKey.Width(15).Render(key),
		styles.HelpDesc.Render(desc),
	)
}

// Run starts the TUI application
func Run(registry *provider.Registry) error {
	app := NewApp(registry)
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
