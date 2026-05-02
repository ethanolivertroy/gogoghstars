package components

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ethanolivertroy/gogoghstars/internal/ui/styles"
)

// HelpModel represents the help screen component
type HelpModel struct {
	width  int
	height int
	goBack bool
}

// NewHelpModel creates a new help screen model
func NewHelpModel(width, height int) *HelpModel {
	return &HelpModel{
		width:  width,
		height: height,
		goBack: false,
	}
}

// SetSize updates the help screen size
func (m *HelpModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// Update handles messages for the help screen
func (m *HelpModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q", "?":
			m.goBack = true
			return nil
		}
	}
	return nil
}

// View renders the help screen
func (m *HelpModel) View() string {
	var b strings.Builder

	// Title
	title := styles.TitleStyle.Render("🌟 GitHub Stars TUI - Help")
	b.WriteString(lipgloss.Place(m.width, 1, lipgloss.Center, lipgloss.Top, title))
	b.WriteString("\n\n")

	// Section style
	sectionStyle := lipgloss.NewStyle().
		Foreground(styles.Primary).
		Bold(true).
		MarginBottom(1)

	keyStyle := lipgloss.NewStyle().
		Foreground(styles.Secondary).
		Bold(true).
		Width(20)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CCCCCC"))

	// Navigation section
	b.WriteString(sectionStyle.Render("📍 Navigation"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("↑/↓ or j/k") + descStyle.Render("Navigate up/down in lists"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Enter") + descStyle.Render("Select item / Confirm action"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Esc") + descStyle.Render("Go back / Cancel"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("q") + descStyle.Render("Quit (from list view) / Go back (from detail view)"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Ctrl+C") + descStyle.Render("Force quit"))
	b.WriteString("\n\n")

	// Tab navigation section
	b.WriteString(sectionStyle.Render("📑 Tab Navigation"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("1-9") + descStyle.Render("Jump to tab by number"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Tab") + descStyle.Render("Next tab"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Shift+Tab") + descStyle.Render("Previous tab"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("[ or Shift+←") + descStyle.Render("Previous page of tabs"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("] or Shift+→") + descStyle.Render("Next page of tabs"))
	b.WriteString("\n\n")

	// List view section
	b.WriteString(sectionStyle.Render("📋 List View"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("/") + descStyle.Render("Search repositories"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Esc") + descStyle.Render("Clear search filter (when active)"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("?") + descStyle.Render("Show this help screen"))
	b.WriteString("\n\n")

	// Search section
	b.WriteString(sectionStyle.Render("🔍 Search"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("status:to-review") + descStyle.Render("Filter by review status"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("status:reviewed") + descStyle.Render("Show reviewed repos"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("tag:golang") + descStyle.Render("Filter by tag"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("lang:python") + descStyle.Render("Filter by language"))
	b.WriteString("\n\n")

	// Detail view section
	b.WriteString(sectionStyle.Render("📄 Detail View"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("t") + descStyle.Render("Add tag"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("n") + descStyle.Render("Edit note"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("l") + descStyle.Render("Manage lists"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("r") + descStyle.Render("Toggle review status"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("o") + descStyle.Render("Open repository in browser"))
	b.WriteString("\n\n")

	// List management section
	b.WriteString(sectionStyle.Render("📝 List Management"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("↑/↓ or j/k") + descStyle.Render("Navigate lists"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Enter / Space") + descStyle.Render("Toggle repo in list"))
	b.WriteString("\n")
	b.WriteString(keyStyle.Render("Tab") + descStyle.Render("Cycle through colors (when creating)"))
	b.WriteString("\n\n")

	// Tips section
	b.WriteString(sectionStyle.Render("💡 Tips"))
	b.WriteString("\n")
	b.WriteString(descStyle.Render("• Cards show ⚠ for to-review, ✓ for reviewed, ○ for none"))
	b.WriteString("\n")
	b.WriteString(descStyle.Render("• Language badges are color-coded to match GitHub"))
	b.WriteString("\n")
	b.WriteString(descStyle.Render("• All GitHub data is fetched live; only metadata is cached"))
	b.WriteString("\n")
	b.WriteString(descStyle.Render("• Use lists to organize repos into projects, learning paths, etc."))
	b.WriteString("\n")
	b.WriteString(descStyle.Render("• Search supports multiple filters: combine status:, tag:, lang:"))
	b.WriteString("\n\n")

	// Footer
	footer := styles.HelpStyle.Render("Press ? or Esc to close this help screen")
	b.WriteString(lipgloss.Place(m.width, 1, lipgloss.Center, lipgloss.Top, footer))

	return b.String()
}

// ShouldGoBack returns whether the user wants to go back
func (m *HelpModel) ShouldGoBack() bool {
	goBack := m.goBack
	m.goBack = false
	return goBack
}
