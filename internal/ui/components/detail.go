package components

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ethanolivertroy/gogoghstars/internal/models"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
	"github.com/ethanolivertroy/gogoghstars/internal/ui/styles"
)

// EditMode represents what the user is currently editing
type EditMode int

const (
	EditModeNone EditMode = iota
	EditModeTag
	EditModeNote
	EditModeListManage
	EditModeCreateList
)

// DetailCommand represents a command to execute from detail view
type DetailCommand struct {
	Type   string // "add_tag", "update_note", "toggle_review", "add_to_list", "remove_from_list", "create_list"
	RepoID int64
	Value  string // tag, note, or list ID
	Name   string // for create_list
	Desc   string // for create_list
	Color  string // for create_list
}

// DetailModel represents the detail view component
type DetailModel struct {
	repo           *models.Repo
	viewport       viewport.Model
	width          int
	height         int
	goBack         bool
	pendingCmd     *DetailCommand
	editMode       EditMode
	tagInput       textinput.Model
	noteInput      textinput.Model

	// List management
	availableLists []*storage.RepoList
	repoLists      []string // List IDs that contain this repo
	listCursor     int
	listNameInput  textinput.Model
	listDescInput  textinput.Model
	colorIndex     int
}

// NewDetailModel creates a new detail view model
func NewDetailModel(repo *models.Repo, width, height int) *DetailModel {
	vp := viewport.New(width, height-4)

	// Create tag input
	tagInput := textinput.New()
	tagInput.Placeholder = "Enter tag name..."
	tagInput.CharLimit = 50

	// Create note input
	noteInput := textinput.New()
	noteInput.Placeholder = "Enter note..."
	noteInput.CharLimit = 500

	// Create list name input
	listNameInput := textinput.New()
	listNameInput.Placeholder = "List name..."
	listNameInput.CharLimit = 50

	// Create list description input
	listDescInput := textinput.New()
	listDescInput.Placeholder = "Description (optional)..."
	listDescInput.CharLimit = 200

	m := &DetailModel{
		repo:           repo,
		viewport:       vp,
		width:          width,
		height:         height,
		goBack:         false,
		editMode:       EditModeNone,
		tagInput:       tagInput,
		noteInput:      noteInput,
		availableLists: []*storage.RepoList{},
		repoLists:      []string{},
		listCursor:     0,
		listNameInput:  listNameInput,
		listDescInput:  listDescInput,
		colorIndex:     0,
	}

	// Set initial content
	m.updateContent()

	return m
}

// SetSize updates the detail view size
func (m *DetailModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport.Width = width
	m.viewport.Height = height // Parent already calculated the correct height
	m.updateContent()
}

// SetLists sets the available lists and which lists contain this repo
func (m *DetailModel) SetLists(availableLists []*storage.RepoList, repoLists []string) {
	m.availableLists = availableLists
	m.repoLists = repoLists
	m.updateContent()
}

// updateContent updates the viewport content with repo details
func (m *DetailModel) updateContent() {
	var b strings.Builder

	// Repository name
	b.WriteString(styles.TitleStyle.Render(m.repo.GitHub.FullName))
	b.WriteString("\n\n")

	// Description
	if m.repo.GitHub.Description != "" {
		b.WriteString(m.repo.GitHub.Description)
		b.WriteString("\n\n")
	}

	// Metadata section
	b.WriteString(styles.SubtitleStyle.Render("Repository Info"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Stars: %d\n", m.repo.GitHub.StarsCount))
	if m.repo.GitHub.Language != "" {
		b.WriteString(fmt.Sprintf("Language: %s\n", styles.RenderLanguage(m.repo.GitHub.Language)))
	}
	b.WriteString(fmt.Sprintf("Last Updated: %s\n", m.repo.GitHub.LastUpdated.Format("2006-01-02")))
	if m.repo.GitHub.IsArchived {
		b.WriteString(styles.ArchivedStyle.Render("⚠ This repository is archived"))
		b.WriteString("\n")
	}
	b.WriteString(fmt.Sprintf("URL: %s\n", m.repo.GitHub.HTMLURL))
	b.WriteString("\n")

	// Topics
	if len(m.repo.GitHub.Topics) > 0 {
		b.WriteString(styles.SubtitleStyle.Render("Topics"))
		b.WriteString("\n")
		for _, topic := range m.repo.GitHub.Topics {
			b.WriteString(styles.RenderTag(topic))
			b.WriteString(" ")
		}
		b.WriteString("\n\n")
	}

	// Review status
	b.WriteString(styles.SubtitleStyle.Render("Review Status"))
	b.WriteString("\n")
	statusIcon := m.repo.ReviewStatusIcon()
	statusStr := m.repo.Metadata.ReviewStatus.String()
	b.WriteString(styles.RenderReviewStatus(statusIcon, statusStr))
	b.WriteString(" ")
	b.WriteString(statusStr)
	b.WriteString("\n\n")

	// Tags
	b.WriteString(styles.SubtitleStyle.Render("Your Tags"))
	b.WriteString("\n")
	if len(m.repo.Metadata.Tags) > 0 {
		for _, tag := range m.repo.Metadata.Tags {
			b.WriteString(styles.RenderTag(tag))
			b.WriteString(" ")
		}
	} else {
		b.WriteString(styles.DimmedStyle.Render("No tags yet. Press 't' to add tags."))
	}
	b.WriteString("\n\n")

	// Note
	b.WriteString(styles.SubtitleStyle.Render("Your Note"))
	b.WriteString("\n")
	if m.repo.Metadata.Note != "" {
		b.WriteString(m.repo.Metadata.Note)
	} else {
		b.WriteString(styles.DimmedStyle.Render("No note yet. Press 'n' to add a note."))
	}
	b.WriteString("\n\n")

	// Lists
	b.WriteString(styles.SubtitleStyle.Render("Lists"))
	b.WriteString("\n")
	if len(m.repoLists) > 0 {
		// Show lists this repo belongs to
		for _, listID := range m.repoLists {
			// Find list name
			for _, list := range m.availableLists {
				if list.ID == listID {
					colorStyle := lipgloss.NewStyle().
						Background(lipgloss.Color(list.Color)).
						Foreground(lipgloss.Color("#FFFFFF")).
						Padding(0, 1).
						MarginRight(1)
					b.WriteString(colorStyle.Render(list.Name))
					b.WriteString(" ")
					break
				}
			}
		}
	} else {
		b.WriteString(styles.DimmedStyle.Render("Not in any lists yet. Press 'l' to manage lists."))
	}
	b.WriteString("\n\n")

	// Help
	b.WriteString(styles.HelpStyle.Render("Press 't' to add tags, 'n' to edit note, 'l' to manage lists, 'r' to toggle review, 'o' to open in browser, 'esc' to go back"))

	m.viewport.SetContent(b.String())
}

// Update handles messages for the detail view
func (m *DetailModel) Update(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd

	// Handle different edit modes
	switch m.editMode {
	case EditModeTag:
		return m.handleTagInput(msg)
	case EditModeNote:
		return m.handleNoteInput(msg)
	case EditModeListManage:
		return m.handleListManageInput(msg)
	case EditModeCreateList:
		return m.handleCreateListInput(msg)
	}

	// Handle normal mode
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			m.goBack = true
			return nil

		case "t":
			// Enter tag edit mode
			m.editMode = EditModeTag
			m.tagInput.SetValue("")
			m.tagInput.Focus()
			return nil

		case "n":
			// Enter note edit mode
			m.editMode = EditModeNote
			m.noteInput.SetValue(m.repo.Metadata.Note)
			m.noteInput.Focus()
			return nil

		case "l":
			// Enter list management mode
			m.editMode = EditModeListManage
			m.listCursor = 0
			return nil

		case "r":
			// Toggle review status
			m.pendingCmd = &DetailCommand{
				Type:   "toggle_review",
				RepoID: m.repo.ID(),
			}
			return nil

		case "o":
			// Open in browser
			openBrowser(m.repo.GitHub.HTMLURL)
			return nil
		}
	}

	// Update viewport
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return tea.Batch(cmds...)
}

// handleTagInput handles tag input mode
func (m *DetailModel) handleTagInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// Add tag
			tag := strings.TrimSpace(m.tagInput.Value())
			if tag != "" {
				m.pendingCmd = &DetailCommand{
					Type:   "add_tag",
					RepoID: m.repo.ID(),
					Value:  tag,
				}
			}
			m.editMode = EditModeNone
			m.tagInput.Blur()
			return nil

		case "esc":
			// Cancel
			m.editMode = EditModeNone
			m.tagInput.Blur()
			return nil
		}
	}

	var cmd tea.Cmd
	m.tagInput, cmd = m.tagInput.Update(msg)
	return cmd
}

// handleNoteInput handles note input mode
func (m *DetailModel) handleNoteInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// Save note
			note := m.noteInput.Value()
			m.pendingCmd = &DetailCommand{
				Type:   "update_note",
				RepoID: m.repo.ID(),
				Value:  note,
			}
			m.editMode = EditModeNone
			m.noteInput.Blur()
			return nil

		case "esc":
			// Cancel
			m.editMode = EditModeNone
			m.noteInput.Blur()
			return nil
		}
	}

	var cmd tea.Cmd
	m.noteInput, cmd = m.noteInput.Update(msg)
	return cmd
}

// handleListManageInput handles list management mode
func (m *DetailModel) handleListManageInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.listCursor > 0 {
				m.listCursor--
			}
			return nil

		case "down", "j":
			maxCursor := len(m.availableLists) // +1 for "Create new list" option
			if m.listCursor < maxCursor {
				m.listCursor++
			}
			return nil

		case "enter", " ":
			// Check if "Create new list" option is selected
			if m.listCursor == len(m.availableLists) {
				// Enter create list mode
				m.editMode = EditModeCreateList
				m.listNameInput.SetValue("")
				m.listDescInput.SetValue("")
				m.colorIndex = 0
				m.listNameInput.Focus()
				return nil
			}

			// Toggle list membership
			if m.listCursor < len(m.availableLists) {
				selectedList := m.availableLists[m.listCursor]

				// Check if repo is already in this list
				inList := false
				for _, listID := range m.repoLists {
					if listID == selectedList.ID {
						inList = true
						break
					}
				}

				if inList {
					// Remove from list
					m.pendingCmd = &DetailCommand{
						Type:   "remove_from_list",
						RepoID: m.repo.ID(),
						Value:  selectedList.ID,
					}
				} else {
					// Add to list
					m.pendingCmd = &DetailCommand{
						Type:   "add_to_list",
						RepoID: m.repo.ID(),
						Value:  selectedList.ID,
					}
				}
			}
			return nil

		case "esc":
			// Exit list management mode
			m.editMode = EditModeNone
			return nil
		}
	}
	return nil
}

// handleCreateListInput handles create list mode
func (m *DetailModel) handleCreateListInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// Check if we're in name input (focused) or description input
			if m.listNameInput.Focused() {
				// Move to description input
				m.listNameInput.Blur()
				m.listDescInput.Focus()
				return nil
			}

			// If in description, create the list
			name := strings.TrimSpace(m.listNameInput.Value())

			// Validate list name
			if name == "" {
				// Don't create if name is empty
				return nil
			}

			// Check if list name already exists
			for _, list := range m.availableLists {
				if list.Name == name {
					// Duplicate name - could show error, but for now just return
					return nil
				}
			}

			desc := strings.TrimSpace(m.listDescInput.Value())
			color := storage.ListColors[m.colorIndex%len(storage.ListColors)]

			m.pendingCmd = &DetailCommand{
				Type:   "create_list",
				RepoID: m.repo.ID(),
				Name:   name,
				Desc:   desc,
				Color:  color,
			}

			// Return to list management mode
			m.editMode = EditModeListManage
			m.listNameInput.Blur()
			m.listDescInput.Blur()
			return nil

		case "tab":
			// Cycle through color options
			m.colorIndex = (m.colorIndex + 1) % len(storage.ListColors)
			return nil

		case "shift+tab":
			// Cycle backwards through color options
			m.colorIndex--
			if m.colorIndex < 0 {
				m.colorIndex = len(storage.ListColors) - 1
			}
			return nil

		case "esc":
			// Cancel and go back to list management
			m.editMode = EditModeListManage
			m.listNameInput.Blur()
			m.listDescInput.Blur()
			return nil
		}
	}

	// Update the focused input
	var cmd tea.Cmd
	if m.listNameInput.Focused() {
		m.listNameInput, cmd = m.listNameInput.Update(msg)
	} else {
		m.listDescInput, cmd = m.listDescInput.Update(msg)
	}
	return cmd
}

// View renders the detail view
func (m *DetailModel) View() string {
	var b strings.Builder

	// Show viewport or input mode
	switch m.editMode {
	case EditModeTag:
		b.WriteString(styles.TitleStyle.Render("Add Tag"))
		b.WriteString("\n\n")
		b.WriteString(m.tagInput.View())
		b.WriteString("\n\n")
		b.WriteString(styles.HelpStyle.Render("Press enter to add, esc to cancel"))

	case EditModeNote:
		b.WriteString(styles.TitleStyle.Render("Edit Note"))
		b.WriteString("\n\n")
		b.WriteString(m.noteInput.View())
		b.WriteString("\n\n")
		b.WriteString(styles.HelpStyle.Render("Press enter to save, esc to cancel"))

	case EditModeListManage:
		b.WriteString(styles.TitleStyle.Render("Manage Lists"))
		b.WriteString("\n\n")

		// Show all available lists with checkboxes
		for i, list := range m.availableLists {
			// Check if repo is in this list
			inList := false
			for _, listID := range m.repoLists {
				if listID == list.ID {
					inList = true
					break
				}
			}

			// Build list item
			var checkbox string
			if inList {
				checkbox = "[✓]"
			} else {
				checkbox = "[ ]"
			}

			// Build list name with color badge
			colorBadge := lipgloss.NewStyle().
				Background(lipgloss.Color(list.Color)).
				Foreground(lipgloss.Color("#FFFFFF")).
				Padding(0, 1).
				Render("  ")

			listLine := fmt.Sprintf("%s %s %s", checkbox, colorBadge, list.Name)

			// Highlight selected
			if i == m.listCursor {
				listLine = styles.SelectedStyle.Render(listLine)
			}

			b.WriteString(listLine)
			b.WriteString("\n")
		}

		// Add "Create new list" option
		b.WriteString("\n")
		createOption := "+ Create new list"
		if m.listCursor == len(m.availableLists) {
			createOption = styles.SelectedStyle.Render(createOption)
		}
		b.WriteString(createOption)
		b.WriteString("\n\n")
		b.WriteString(styles.HelpStyle.Render("↑/↓ to navigate, enter/space to toggle, esc to cancel"))

	case EditModeCreateList:
		b.WriteString(styles.TitleStyle.Render("Create New List"))
		b.WriteString("\n\n")

		// List name input
		b.WriteString("Name:\n")
		b.WriteString(m.listNameInput.View())
		b.WriteString("\n\n")

		// List description input
		b.WriteString("Description (optional):\n")
		b.WriteString(m.listDescInput.View())
		b.WriteString("\n\n")

		// Color picker
		b.WriteString("Color (tab to cycle):\n")
		selectedColor := storage.ListColors[m.colorIndex%len(storage.ListColors)]
		for i, color := range storage.ListColors {
			colorBox := lipgloss.NewStyle().
				Background(lipgloss.Color(color)).
				Foreground(lipgloss.Color("#FFFFFF")).
				Padding(0, 1).
				Render("  ")

			if i == m.colorIndex {
				colorBox = lipgloss.NewStyle().
					Border(lipgloss.NormalBorder()).
					BorderForeground(lipgloss.Color("#FFFFFF")).
					Padding(0).
					Render(colorBox)
			}

			b.WriteString(colorBox)
			b.WriteString(" ")

			// Line break every 5 colors
			if (i+1)%5 == 0 {
				b.WriteString("\n")
			}
		}
		b.WriteString("\n\n")

		// Preview
		previewStyle := lipgloss.NewStyle().
			Background(lipgloss.Color(selectedColor)).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 2).
			Bold(true)
		if m.listNameInput.Value() != "" {
			b.WriteString("Preview: ")
			b.WriteString(previewStyle.Render(m.listNameInput.Value()))
			b.WriteString("\n\n")
		}

		b.WriteString(styles.HelpStyle.Render("Enter to confirm, tab to change color, esc to cancel"))

	default:
		b.WriteString(m.viewport.View())
	}

	return b.String()
}

// ShouldGoBack returns whether the user wants to go back
func (m *DetailModel) ShouldGoBack() bool {
	goBack := m.goBack
	m.goBack = false
	return goBack
}

// GetCommand returns a pending command to execute
func (m *DetailModel) GetCommand() *DetailCommand {
	cmd := m.pendingCmd
	m.pendingCmd = nil
	return cmd
}

// openBrowser opens a URL in the default browser
func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported platform")
	}

	return cmd.Start()
}
