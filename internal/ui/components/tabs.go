package components

import (
	"fmt"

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
}

// NewTabsModel creates a new tabs model
func NewTabsModel(width int) *TabsModel {
	return &TabsModel{
		tabs:      []TabItem{},
		activeTab: 0,
		width:     width,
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
}

// SelectTab directly selects a tab by index
func (m *TabsModel) SelectTab(index int) {
	if index >= 0 && index < len(m.tabs) {
		m.activeTab = index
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

// View renders the tab bar
func (m *TabsModel) View() string {
	if len(m.tabs) == 0 {
		return ""
	}

	var renderedTabs []string

	for i, tab := range m.tabs {
		var style lipgloss.Style
		isActive := i == m.activeTab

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
	row := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)

	// Add subtle bottom border for the entire tab bar
	gap := m.width - lipgloss.Width(row)
	if gap > 0 {
		gapStyle := lipgloss.NewStyle().
			Border(tabBarGapBorder(), true).
			BorderForeground(styles.Subtle).
			Width(gap - 2)
		row = lipgloss.JoinHorizontal(lipgloss.Bottom, row, gapStyle.Render(""))
	}

	return row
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
