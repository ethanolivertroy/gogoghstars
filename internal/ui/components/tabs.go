package components

import (
	"fmt"

	"github.com/charmbracelet/bubbles/paginator"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
	"github.com/ethanolivertroy/gogoghstars/internal/ui/styles"
)

// TabItem represents a single tab
type TabItem struct {
	Title        string // Display title (e.g., "All Stars", "Work")
	ListID       string // "all-stars" or list UUID
	Color        string // Hex color for this tab
	Count        int    // Number of repos in this list/tab
	IsFromGitHub bool   // True if synced from GitHub
}

// TabsModel manages the tab bar
type TabsModel struct {
	tabs      []TabItem
	activeTab int
	width     int

	// Pagination state for handling tab overflow
	paginator paginator.Model
	perPage   int // Number of tabs per page
}

// NewTabsModel creates a new tabs model
func NewTabsModel(width int) *TabsModel {
	p := paginator.New()
	p.Type = paginator.Arabic // Shows "Page 1 of 2"
	p.PerPage = 7
	p.ActiveDot = lipgloss.NewStyle().
		Foreground(styles.Primary).
		Render("•")
	p.InactiveDot = lipgloss.NewStyle().
		Foreground(styles.Subtle).
		Render("•")

	return &TabsModel{
		tabs:      []TabItem{},
		activeTab: 0,
		width:     width,
		paginator: p,
		perPage:   7,
	}
}

// SetTabs sets the tabs from lists
func (m *TabsModel) SetTabs(lists []*storage.RepoList, reposByList map[string][]interface{}) {
	m.tabs = make([]TabItem, 0, len(lists)+1)

	// First tab: All Stars
	allStarsCount := 0
	if repos, ok := reposByList["all-stars"]; ok {
		allStarsCount = len(repos)
	}

	m.tabs = append(m.tabs, TabItem{
		Title:  "All Stars",
		ListID: "all-stars",
		Color:  "#7D79F6", // Primary purple
		Count:  allStarsCount,
	})

	// Additional tabs for each list
	for i, list := range lists {
		count := 0
		if repos, ok := reposByList[list.ID]; ok {
			count = len(repos)
		}

		// Use list color or fall back to palette
		color := list.Color
		if color == "" {
			color = storage.GetColorForIndex(i + 1)
		}

		m.tabs = append(m.tabs, TabItem{
			Title:        list.Name,
			ListID:       list.ID,
			Color:        color,
			Count:        count,
			IsFromGitHub: list.IsFromGitHub,
		})
	}

	// Ensure active tab is valid
	if m.activeTab >= len(m.tabs) {
		m.activeTab = 0
	}

	// Configure paginator based on tab count
	totalPages := (len(m.tabs) + m.perPage - 1) / m.perPage
	m.paginator.SetTotalPages(totalPages)

	// Ensure active tab is on current page
	m.ensureActiveTabOnCurrentPage()
}

// Update handles messages
func (m *TabsModel) Update(msg tea.Msg) tea.Cmd {
	// Tab navigation will be handled by parent
	return nil
}

// NextTab moves to the next tab
func (m *TabsModel) NextTab() {
	if len(m.tabs) == 0 {
		return
	}
	m.activeTab = (m.activeTab + 1) % len(m.tabs)

	// Auto-switch page if needed
	newPage := m.activeTab / m.perPage
	if newPage != m.paginator.Page {
		m.paginator.Page = newPage
	}
}

// PrevTab moves to the previous tab
func (m *TabsModel) PrevTab() {
	if len(m.tabs) == 0 {
		return
	}
	m.activeTab--
	if m.activeTab < 0 {
		m.activeTab = len(m.tabs) - 1
	}

	// Auto-switch page if needed
	newPage := m.activeTab / m.perPage
	if newPage != m.paginator.Page {
		m.paginator.Page = newPage
	}
}

// SelectTab directly selects a tab by index
func (m *TabsModel) SelectTab(index int) {
	if index >= 0 && index < len(m.tabs) {
		m.activeTab = index

		// Auto-switch page
		newPage := index / m.perPage
		if newPage != m.paginator.Page {
			m.paginator.Page = newPage
		}
	}
}

// NextPage navigates to the next page of tabs
func (m *TabsModel) NextPage() {
	m.paginator.NextPage()
	// Move active tab to first tab of new page
	m.activeTab = m.paginator.Page * m.perPage
	if m.activeTab >= len(m.tabs) {
		m.activeTab = len(m.tabs) - 1
	}
}

// PrevPage navigates to the previous page of tabs
func (m *TabsModel) PrevPage() {
	m.paginator.PrevPage()
	// Move active tab to first tab of new page
	m.activeTab = m.paginator.Page * m.perPage
}

// ensureActiveTabOnCurrentPage synchronizes active tab with current page
func (m *TabsModel) ensureActiveTabOnCurrentPage() {
	if len(m.tabs) == 0 {
		return
	}

	// Calculate which page the active tab is on
	activePage := m.activeTab / m.perPage

	// If page mismatch, move active tab to first tab of current page
	if activePage != m.paginator.Page {
		m.activeTab = m.paginator.Page * m.perPage
		if m.activeTab >= len(m.tabs) {
			m.activeTab = len(m.tabs) - 1
		}
	}
}

// ActiveTab returns the currently active tab
func (m *TabsModel) ActiveTab() TabItem {
	if m.activeTab < 0 || m.activeTab >= len(m.tabs) {
		return TabItem{}
	}
	return m.tabs[m.activeTab]
}

// ActiveTabIndex returns the index of the active tab
func (m *TabsModel) ActiveTabIndex() int {
	return m.activeTab
}

// SetWidth updates the width
func (m *TabsModel) SetWidth(width int) {
	m.width = width
}

// View renders the tab bar and returns the rendered string and its height
func (m *TabsModel) View() (string, int) {
	if len(m.tabs) == 0 {
		return "", 0
	}

	// Use paginator to get visible tab range
	start, end := m.paginator.GetSliceBounds(len(m.tabs))
	visibleTabs := m.tabs[start:end]

	// Render only visible tabs
	var renderedTabs []string
	for i, tab := range visibleTabs {
		globalIndex := start + i
		isActive := globalIndex == m.activeTab

		var style lipgloss.Style
		if isActive {
			// Active tab style with custom color
			style = lipgloss.NewStyle().
				Border(activeTabBorder(), true).
				BorderForeground(lipgloss.Color(tab.Color)).
				Background(lipgloss.Color(tab.Color)).
				Foreground(lipgloss.Color("#FFFFFF")).
				Padding(0, 2).
				Bold(true)
		} else {
			// Inactive tab style
			style = lipgloss.NewStyle().
				Border(inactiveTabBorder(), true).
				BorderForeground(styles.Subtle).
				Foreground(styles.Subtle).
				Padding(0, 2)
		}

		// Add origin icon for non-"All Stars" tabs
		icon := ""
		if tab.ListID != "all-stars" {
			if tab.IsFromGitHub {
				icon = "🔗 " // Synced with GitHub
			} else {
				icon = "📍 " // Local only
			}
		}

		// Tab title with count badge
		title := icon + tab.Title
		if tab.Count > 0 {
			badge := fmt.Sprintf(" %d", tab.Count)
			badgeStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#999999"))
			if isActive {
				badgeStyle = badgeStyle.Foreground(lipgloss.Color("#FFFFFF"))
			}
			title = title + badgeStyle.Render(badge)
		}

		renderedTabs = append(renderedTabs, style.Render(title))
	}

	// Join tabs horizontally
	row := ""
	if len(renderedTabs) > 0 {
		row = lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)
	}

	// Add page indicator
	pageIndicator := m.paginator.View()
	pageStyle := lipgloss.NewStyle().
		Foreground(styles.Subtle).
		MarginLeft(2)

	tabBar := lipgloss.JoinHorizontal(
		lipgloss.Top,
		row,
		pageStyle.Render(pageIndicator),
	)

	// Fill gap (prevent negative widths)
	gap := m.width - lipgloss.Width(tabBar)
	if gap > 2 {
		gapWidth := gap - 2
		if gapWidth < 0 {
			gapWidth = 0
		}
		gapStyle := lipgloss.NewStyle().
			Border(tabBarGapBorder(), true).
			BorderForeground(styles.Subtle).
			Width(gapWidth)
		tabBar = lipgloss.JoinHorizontal(lipgloss.Top, tabBar, gapStyle.Render(""))
	}

	// Measure actual height
	height := lipgloss.Height(tabBar)

	return tabBar, height
}

// Border definitions for tabs (similar to Lip Gloss example)

func activeTabBorder() lipgloss.Border {
	border := lipgloss.RoundedBorder()
	border.Bottom = " "
	border.BottomLeft = "│"
	border.BottomRight = "│"
	return border
}

func inactiveTabBorder() lipgloss.Border {
	border := lipgloss.Border{
		Top:         "─",
		Bottom:      "─",
		Left:        "│",
		Right:       "│",
		TopLeft:     "╭",
		TopRight:    "╮",
		BottomLeft:  "┴",
		BottomRight: "┴",
	}
	return border
}

func tabBarGapBorder() lipgloss.Border {
	border := lipgloss.Border{
		Top:         "",
		Bottom:      "─",
		Left:        "",
		Right:       "",
		TopLeft:     "",
		TopRight:    "",
		BottomLeft:  "",
		BottomRight: "",
	}
	return border
}

// Helper to format numbers (1.2k, 15.3k, etc.)
func formatCount(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	} else if n < 10000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000.0)
	}
	return fmt.Sprintf("%.0fk", float64(n)/1000.0)
}
