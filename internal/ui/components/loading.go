package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ethanolivertroy/gogoghstars/internal/ui/styles"
)

// LoadingModel represents the loading screen component
type LoadingModel struct {
	spinner  spinner.Model
	progress progress.Model
	message  string
	current  int
	total    int
	width    int
	height   int
}

// NewLoadingModel creates a new loading screen model
func NewLoadingModel(width, height int) *LoadingModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.Primary)

	p := progress.New(progress.WithDefaultGradient())
	p.Width = width - 10
	if p.Width > 50 {
		p.Width = 50
	}

	return &LoadingModel{
		spinner:  s,
		progress: p,
		message:  "Initializing...",
		current:  0,
		total:    0,
		width:    width,
		height:   height,
	}
}

// Init initializes the loading model
func (m *LoadingModel) Init() tea.Cmd {
	return m.spinner.Tick
}

// SetMessage updates the loading message
func (m *LoadingModel) SetMessage(msg string) {
	m.message = msg
}

// SetProgress updates the progress counter
func (m *LoadingModel) SetProgress(current, total int) {
	m.current = current
	m.total = total
}

// SetSize updates the loading screen size
func (m *LoadingModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.progress.Width = width - 10
	if m.progress.Width > 50 {
		m.progress.Width = 50
	}
}

// Update handles messages for the loading screen
func (m *LoadingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

// View renders the loading screen
func (m *LoadingModel) View() string {
	var b strings.Builder

	// Calculate vertical padding to center content
	contentHeight := 10 // Approximate height of our content
	topPadding := (m.height - contentHeight) / 2
	if topPadding < 0 {
		topPadding = 0
	}

	// Add vertical padding
	for i := 0; i < topPadding; i++ {
		b.WriteString("\n")
	}

	// Title
	title := styles.TitleStyle.Render("⭐ GitHub Stars TUI")
	b.WriteString(center(title, m.width))
	b.WriteString("\n\n")

	// Spinner and message
	spinnerLine := fmt.Sprintf("%s  %s", m.spinner.View(), m.message)
	b.WriteString(center(spinnerLine, m.width))
	b.WriteString("\n\n")

	// Progress counter if we have a total
	if m.total > 0 {
		progressText := fmt.Sprintf("(%d/%d)", m.current, m.total)
		b.WriteString(center(progressText, m.width))
		b.WriteString("\n\n")

		// Progress bar
		percent := float64(m.current) / float64(m.total)
		progressBar := m.progress.ViewAs(percent)
		b.WriteString(center(progressBar, m.width))
		b.WriteString("\n\n")

		// Percentage
		percentText := fmt.Sprintf("%d%%", int(percent*100))
		b.WriteString(center(percentText, m.width))
	} else {
		// Just show a message if no progress yet
		b.WriteString(center("This may take a moment...", m.width))
	}

	return b.String()
}

// center centers text within a given width
func center(s string, width int) string {
	// Remove ANSI codes for length calculation
	plainLen := lipgloss.Width(s)
	if plainLen >= width {
		return s
	}

	leftPadding := (width - plainLen) / 2
	return strings.Repeat(" ", leftPadding) + s
}
