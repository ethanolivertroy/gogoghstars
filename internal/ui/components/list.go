package components

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ethanolivertroy/gogoghstars/internal/models"
	"github.com/ethanolivertroy/gogoghstars/internal/ui/styles"
)

// ListModel represents the list view component
type ListModel struct {
	list          list.Model
	repos         []*models.Repo
	filteredRepos []*models.Repo
	width         int
	height        int
	selectedRepo  *models.Repo
	searchInput   textinput.Model
	searchMode    bool
	searchQuery   string
}

// repoItem wraps a Repo for the list.Item interface
type repoItem struct {
	repo *models.Repo
}

// FilterValue implements list.Item
func (i repoItem) FilterValue() string {
	return i.repo.FilterValue()
}

// Title implements list.DefaultItem
func (i repoItem) Title() string {
	return i.repo.Title()
}

// Description implements list.DefaultItem
func (i repoItem) Description() string {
	desc := i.repo.GitHub.Description
	if desc == "" {
		desc = "(no description)"
	}
	return styles.TruncateString(desc, 100)
}

// repoCardDelegate is a custom list delegate that renders repos as cards
type repoCardDelegate struct {
	width  int
	height int
}

// Height returns the delegate's preferred height
func (d repoCardDelegate) Height() int {
	return 6 // Card height: border(2) + padding(2) + content(~2)
}

// Spacing returns spacing between items
func (d repoCardDelegate) Spacing() int {
	return 0 // Cards have margin-bottom built in
}

// Update forwards updates
func (d repoCardDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// Render renders a repo as a card
func (d repoCardDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	repoItem, ok := item.(repoItem)
	if !ok {
		return
	}

	repo := repoItem.repo
	isSelected := index == m.Index()

	// Choose card style
	cardStyle := styles.RepoCardStyle
	if isSelected {
		cardStyle = styles.RepoCardSelectedStyle
	}

	// Build card content
	var content strings.Builder

	// Header: repo name + star count
	repoName := repo.GitHub.FullName
	starCount := styles.RenderStarCount(repo.GitHub.StarsCount)
	headerWidth := d.width - 8 // Account for padding and borders
	nameWidth := headerWidth - lipgloss.Width(starCount) - 2

	nameStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.Primary)
	if isSelected {
		nameStyle = nameStyle.Foreground(lipgloss.Color("#FFFFFF"))
	}

	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		nameStyle.Render(styles.TruncateString(repoName, nameWidth)),
		"  ",
		starCount,
	)
	content.WriteString(header)
	content.WriteString("\n")

	// Language badges
	if repo.GitHub.Language != "" {
		content.WriteString(styles.RenderLanguageWithColor(repo.GitHub.Language))
		content.WriteString("  ")
	}

	// Topics (first 2)
	topicCount := 0
	for _, topic := range repo.GitHub.Topics {
		if topicCount >= 2 {
			break
		}
		topicStyle := lipgloss.NewStyle().
			Background(lipgloss.Color("#3A3A4A")).
			Foreground(lipgloss.Color("#AAAAAA")).
			Padding(0, 1).
			MarginRight(1)
		content.WriteString(topicStyle.Render(topic))
		topicCount++
	}

	if topicCount > 0 {
		content.WriteString("\n")
	}

	// Description (truncated to 2 lines)
	desc := repo.GitHub.Description
	if desc == "" {
		desc = "(no description)"
	}
	descStyle := lipgloss.NewStyle().
		Foreground(styles.Subtle).
		Width(headerWidth)
	if isSelected {
		descStyle = descStyle.Foreground(lipgloss.Color("#CCCCCC"))
	}
	content.WriteString("\n")
	content.WriteString(descStyle.Render(styles.TruncateString(desc, headerWidth*2)))
	content.WriteString("\n\n")

	// Metadata row: review status + tags
	var metaParts []string

	// Review status icon
	reviewIcon := styles.RenderReviewStatusIcon(repo.Metadata.ReviewStatus)
	metaParts = append(metaParts, reviewIcon)

	// Tags (max 3)
	tagCount := 0
	for _, tag := range repo.Metadata.Tags {
		if tagCount >= 3 {
			break
		}
		tagStyle := lipgloss.NewStyle().
			Foreground(styles.Secondary).
			Bold(true)
		metaParts = append(metaParts, tagStyle.Render("#"+tag))
		tagCount++
	}

	if len(repo.Metadata.Tags) > 3 {
		moreStyle := lipgloss.NewStyle().Foreground(styles.Subtle)
		metaParts = append(metaParts, moreStyle.Render(fmt.Sprintf("+%d", len(repo.Metadata.Tags)-3)))
	}

	if len(metaParts) > 0 {
		content.WriteString(strings.Join(metaParts, "  "))
	}

	// Render card and write to output
	fmt.Fprint(w, cardStyle.Render(content.String()))
}

// NewListModel creates a new list view model
func NewListModel(width, height int) *ListModel {
	// Create custom card delegate
	delegate := repoCardDelegate{
		width:  width,
		height: height,
	}

	// Create list
	l := list.New([]list.Item{}, delegate, width, height-3) // Reserve space for search
	l.Title = "GitHub Stars"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(false) // We'll handle filtering ourselves
	l.Styles.Title = styles.TitleStyle

	// Create search input
	searchInput := textinput.New()
	searchInput.Placeholder = "Search repos... (try: status:to-review, tag:golang, lang:python)"
	searchInput.CharLimit = 100
	searchInput.Width = width - 4

	return &ListModel{
		list:          l,
		repos:         []*models.Repo{},
		filteredRepos: []*models.Repo{},
		width:         width,
		height:        height,
		searchInput:   searchInput,
		searchMode:    false,
		searchQuery:   "",
	}
}

// SetRepos sets the repositories to display
func (m *ListModel) SetRepos(repos []*models.Repo) {
	m.repos = repos
	m.applyFilter()
}

// applyFilter applies the current search query to filter repos
func (m *ListModel) applyFilter() {
	if m.searchQuery == "" {
		m.filteredRepos = m.repos
	} else {
		m.filteredRepos = make([]*models.Repo, 0)
		for _, repo := range m.repos {
			if repo.MatchesSearch(m.searchQuery) {
				m.filteredRepos = append(m.filteredRepos, repo)
			}
		}
	}

	// Convert to list items
	items := make([]list.Item, len(m.filteredRepos))
	for i, repo := range m.filteredRepos {
		items[i] = repoItem{repo: repo}
	}

	m.list.SetItems(items)
}

// SetSize updates the list size
func (m *ListModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.list.SetWidth(width)
	m.list.SetHeight(height) // Parent already calculated the correct height
	m.searchInput.Width = width - 4
}

// Update handles messages for the list view
func (m *ListModel) Update(msg tea.Msg) tea.Cmd {
	// If in search mode, handle search input
	if m.searchMode {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				// Apply search and exit search mode
				m.searchQuery = m.searchInput.Value()
				m.searchMode = false
				m.searchInput.Blur()
				m.applyFilter()
				return nil
			case "esc":
				// Cancel search
				if m.searchInput.Value() == "" && m.searchQuery == "" {
					// If no search, just exit search mode
					m.searchMode = false
					m.searchInput.Blur()
				} else {
					// Clear search
					m.searchInput.SetValue("")
					m.searchQuery = ""
					m.searchMode = false
					m.searchInput.Blur()
					m.applyFilter()
				}
				return nil
			}
		}

		// Update search input
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		return cmd
	}

	// Normal mode
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// Get selected item
			if item, ok := m.list.SelectedItem().(repoItem); ok {
				m.selectedRepo = item.repo
			}
			return nil
		case "/":
			// Enter search mode
			m.searchMode = true
			m.searchInput.Focus()
			// Pre-fill with current query if any
			if m.searchQuery != "" {
				m.searchInput.SetValue(m.searchQuery)
			}
			return nil
		case "esc":
			// Clear filter if active
			if m.searchQuery != "" {
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.applyFilter()
				return nil
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

// View renders the list view
func (m *ListModel) View() string {
	var b strings.Builder

	// Render search bar if in search mode or has active filter
	if m.searchMode {
		b.WriteString(styles.InputStyle.Render("Search: "+m.searchInput.View()))
		b.WriteString("\n")
		b.WriteString(styles.HelpStyle.Render("Press enter to search, esc to cancel"))
		b.WriteString("\n\n")
	} else if m.searchQuery != "" {
		filterInfo := styles.SuccessStyle.Render("Filter: " + m.searchQuery)
		filterInfo += " " + styles.HelpStyle.Render(fmt.Sprintf("(%d results, press / to change, esc to clear)", len(m.filteredRepos)))
		b.WriteString(filterInfo)
		b.WriteString("\n\n")
	}

	// Check for empty states
	if len(m.repos) == 0 {
		// No repos at all
		emptyMsg := styles.DimmedStyle.Render("No repositories found. Make sure you have starred some repos on GitHub!")
		b.WriteString("\n\n")
		b.WriteString(emptyMsg)
		return b.String()
	} else if len(m.filteredRepos) == 0 && m.searchQuery != "" {
		// Search returned no results
		emptyMsg := styles.DimmedStyle.Render("No repositories match your search. Try a different query.")
		b.WriteString("\n\n")
		b.WriteString(emptyMsg)
		return b.String()
	} else if len(m.filteredRepos) == 0 {
		// List is empty (current tab has no repos)
		emptyMsg := styles.DimmedStyle.Render("This list is empty. Press 'l' in detail view to add repos to this list.")
		b.WriteString("\n\n")
		b.WriteString(emptyMsg)
		return b.String()
	}

	// Render list
	b.WriteString(m.list.View())

	return b.String()
}

// SelectedRepo returns the currently selected repository (if Enter was pressed)
func (m *ListModel) SelectedRepo() *models.Repo {
	repo := m.selectedRepo
	m.selectedRepo = nil // Reset after retrieval
	return repo
}
