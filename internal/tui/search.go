package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/anthropics/prompthistory/internal/model"
)

// SearchResultItem wraps a search result for the list
type SearchResultItem struct {
	Result model.SearchResult
}

// FilterValue returns the filter value
func (i SearchResultItem) FilterValue() string {
	return i.Result.SessionTitle + " " + i.Result.Snippet
}

// Title returns the title
func (i SearchResultItem) Title() string {
	title := i.Result.SessionTitle
	if title == "" {
		title = i.Result.Session.Title
	}
	if title == "" {
		title = i.Result.Session.Project
	}
	if title == "" {
		title = "(untitled)"
	}
	return title
}

// Description returns the description
func (i SearchResultItem) Description() string {
	snippet := i.Result.Snippet
	if snippet == "" {
		return ""
	}
	snippet = strings.ReplaceAll(snippet, "\n", " ")
	if len(snippet) > 80 {
		snippet = snippet[:77] + "..."
	}
	return snippet
}

// SearchResultDelegate is a custom delegate for search results
type SearchResultDelegate struct {
	Styles *Styles
}

// Height returns the height
func (d SearchResultDelegate) Height() int { return 3 }

// Spacing returns the spacing
func (d SearchResultDelegate) Spacing() int { return 0 }

// Update handles messages
func (d SearchResultDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// Render renders a result
func (d SearchResultDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(SearchResultItem)
	if !ok {
		return
	}

	isSelected := index == m.Index()

	// Provider badge
	providerBadge := "CC"
	badgeStyle := d.Styles.ProviderBadgeCC
	if item.Result.Provider == model.ProviderOpenCode {
		providerBadge = "OC"
		badgeStyle = d.Styles.ProviderBadgeOC
	}
	badge := badgeStyle.Render(providerBadge)

	// Title
	title := item.Title()
	if len(title) > 45 {
		title = title[:42] + "..."
	}

	cursor := "  "
	titleStyle := d.Styles.ListTitle
	if isSelected {
		cursor = lipgloss.NewStyle().Foreground(AccentColor).Render("▸ ")
		titleStyle = titleStyle.Foreground(PrimaryColor).Bold(true)
	}

	// Snippet
	snippet := item.Description()
	snippetStyle := d.Styles.ListDesc

	fmt.Fprintf(w, "%s%s %s\n", cursor, badge, titleStyle.Render(title))
	if snippet != "" {
		fmt.Fprintf(w, "      %s\n", snippetStyle.Render(snippet))
	} else {
		fmt.Fprint(w, "\n")
	}
}

// FocusState represents which component is focused in search
type FocusState int

const (
	FocusInput FocusState = iota
	FocusResults
)

// SearchModel represents the search view
type SearchModel struct {
	input       textinput.Model
	results     list.Model
	query       string
	styles      *Styles
	keys        KeyMap
	width       int
	height      int
	focusState  FocusState
	hasQuery    bool
	hasSearched bool // true if user has submitted a search
	cancelled   bool // true if user pressed Esc to cancel
}

// NewSearchModel creates a new search model
func NewSearchModel(styles *Styles, keys KeyMap) SearchModel {
	ti := textinput.New()
	ti.Placeholder = "Search sessions..."
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 60
	ti.Prompt = "/ "
	ti.PromptStyle = styles.SearchPrompt
	ti.TextStyle = lipgloss.NewStyle().Foreground(TextColor)

	delegate := SearchResultDelegate{Styles: styles}
	l := list.New([]list.Item{}, delegate, 80, 10)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)

	return SearchModel{
		input:      ti,
		results:    l,
		styles:     styles,
		keys:       keys,
		focusState: FocusInput,
	}
}

// Init initializes the model
func (m SearchModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages
func (m SearchModel) Update(msg tea.Msg) (SearchModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = msg.Width - 8
		m.results.SetSize(msg.Width-4, msg.Height-12)

	case tea.KeyMsg:
		switch {
		// Ctrl+U clears the search input
		case msg.Type == tea.KeyCtrlU:
			m.input.SetValue("")
			m.query = ""
			m.hasSearched = false
			m.results.SetItems([]list.Item{})
			if m.focusState != FocusInput {
				m.focusState = FocusInput
				m.input.Focus()
				return m, textinput.Blink
			}
			return m, nil

		// Tab switches between input and results
		case msg.Type == tea.KeyTab:
			if m.hasSearched && len(m.results.Items()) > 0 {
				if m.focusState == FocusInput {
					m.focusState = FocusResults
					m.input.Blur()
				} else {
					m.focusState = FocusInput
					m.input.Focus()
					return m, textinput.Blink
				}
			}
			return m, nil

		// Arrow keys navigate results when in results mode
		case msg.Type == tea.KeyUp || msg.String() == "k":
			if m.focusState == FocusResults && m.hasSearched {
				var cmd tea.Cmd
				m.results, cmd = m.results.Update(msg)
				return m, cmd
			}

		case msg.Type == tea.KeyDown || msg.String() == "j":
			if m.focusState == FocusResults && m.hasSearched {
				var cmd tea.Cmd
				m.results, cmd = m.results.Update(msg)
				return m, cmd
			}

		// Enter submits search or selects result
		case msg.Type == tea.KeyEnter:
			if m.focusState == FocusInput && m.input.Value() != "" {
				// Switch to results mode after submitting
				m.focusState = FocusResults
				m.input.Blur()
				m.hasSearched = true
			}
			// Note: actual search is triggered by app.go

		// Esc cancels search and goes back to list
		case msg.Type == tea.KeyEsc:
			m.cancelled = true
			return m, nil

		// / focuses the input from results mode
		case msg.String() == "/":
			if m.focusState == FocusResults {
				m.focusState = FocusInput
				m.input.Focus()
				return m, textinput.Blink
			}
		}
	}

	// Update input if focused
	if m.focusState == FocusInput {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
		m.query = m.input.Value()
	}

	return m, tea.Batch(cmds...)
}

// View renders the model
func (m SearchModel) View() string {
	var b strings.Builder

	// Title
	titleIcon := lipgloss.NewStyle().Foreground(AccentColor).Render("⚡")
	if m.query != "" {
		b.WriteString(titleIcon + " " + m.styles.HeaderTitle.Render(fmt.Sprintf("Search: %q", m.query)))
	} else {
		b.WriteString(titleIcon + " " + m.styles.HeaderTitle.Render("Search Sessions"))
	}
	b.WriteString("\n\n")

	// Search input with visual feedback for focus state
	inputStyle := m.styles.SearchInput.Width(m.width - 6)
	if m.focusState == FocusInput {
		inputStyle = inputStyle.BorderForeground(PrimaryColor)
	} else {
		inputStyle = inputStyle.BorderForeground(SubtleColor)
	}
	b.WriteString(inputStyle.Render(m.input.View()))
	b.WriteString("\n")

	// Focus indicator
	if m.focusState == FocusInput {
		indicator := lipgloss.NewStyle().Foreground(PrimaryColor).Render("  ● input")
		b.WriteString(indicator)
	} else if m.focusState == FocusResults {
		indicator := lipgloss.NewStyle().Foreground(SecondaryColor).Render("  ● results")
		b.WriteString(indicator)
	}
	b.WriteString("\n\n")

	// Results or help text
	if m.hasSearched {
		if len(m.results.Items()) == 0 {
			b.WriteString(m.styles.Empty.Render(fmt.Sprintf("No results found for %q", m.query)))
		} else {
			// Results header
			countText := fmt.Sprintf("%d result(s) found", len(m.results.Items()))
			b.WriteString(m.styles.HeaderInfo.Render(countText))
			b.WriteString("\n\n")
			b.WriteString(m.results.View())
		}
	} else {
		helpStyle := lipgloss.NewStyle().Foreground(DimColor).Padding(1, 2)
		b.WriteString(helpStyle.Render("Enter to search  •  Tab to switch focus  •  Esc to cancel  •  Ctrl+U to clear"))
	}

	return b.String()
}

// Query returns the current query
func (m SearchModel) Query() string {
	return m.query
}

// SetResults updates the search results
func (m *SearchModel) SetResults(results []model.SearchResult) {
	items := make([]list.Item, len(results))
	for i, r := range results {
		items[i] = SearchResultItem{Result: r}
	}
	m.results.SetItems(items)
	m.hasSearched = true
	m.hasQuery = len(results) > 0 || m.query != ""
}

// SelectedResult returns the selected result
func (m SearchModel) SelectedResult() *model.SearchResult {
	if item, ok := m.results.SelectedItem().(SearchResultItem); ok {
		return &item.Result
	}
	return nil
}

// SetSize updates the size
func (m *SearchModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.input.Width = width - 8
	m.results.SetSize(width-4, height-12)
}

// Focus focuses the input
func (m *SearchModel) Focus() tea.Cmd {
	m.focusState = FocusInput
	return m.input.Focus()
}

// Reset clears the search
func (m *SearchModel) Reset() {
	m.input.SetValue("")
	m.query = ""
	m.hasQuery = false
	m.hasSearched = false
	m.cancelled = false
	m.results.SetItems([]list.Item{})
	m.focusState = FocusInput
	m.input.Focus()
}

// IsFocused returns true if input is focused
func (m SearchModel) IsFocused() bool {
	return m.focusState == FocusInput
}

// IsCancelled returns true if user cancelled the search
func (m SearchModel) IsCancelled() bool {
	return m.cancelled
}

// ClearCancelled resets the cancelled flag
func (m *SearchModel) ClearCancelled() {
	m.cancelled = false
}

// HasResults returns true if there are search results
func (m SearchModel) HasResults() bool {
	return len(m.results.Items()) > 0
}
