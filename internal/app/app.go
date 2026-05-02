package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ethanolivertroy/gogoghstars/internal/github"
	"github.com/ethanolivertroy/gogoghstars/internal/models"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
	"github.com/ethanolivertroy/gogoghstars/internal/ui/components"
)

// Model is the root Bubble Tea model
type Model struct {
	state    *models.AppState
	ghClient *github.Client
	store    storage.Storage

	// All repositories
	allRepos []*models.Repo

	// Lists and organization
	lists         []*storage.RepoList
	reposByList   map[string][]*models.Repo
	currentListID string

	// Component models
	tabsView    *components.TabsModel
	listView    *components.ListModel
	detailView  *components.DetailModel
	loadingView *components.LoadingModel
	helpView    *components.HelpModel

	// Status bar messages
	statusMsg string
	errorMsg  string

	// Window size
	width  int
	height int

	// Loading and ready flags
	showLoading bool
	ready       bool

	// Program reference for sending messages
	program *tea.Program

	// Pending repo to add to newly created list
	pendingRepoIDForNewList int64
}

// NewModel creates a new root model
func NewModel(ghClient *github.Client, store storage.Storage, username string) *Model {
	state := models.NewAppState()
	state.Username = username

	return &Model{
		state:         state,
		ghClient:      ghClient,
		store:         store,
		allRepos:      []*models.Repo{},
		lists:         []*storage.RepoList{},
		reposByList:   make(map[string][]*models.Repo),
		currentListID: "all-stars",
		tabsView:      components.NewTabsModel(80),
		loadingView:   components.NewLoadingModel(80, 24),
		helpView:      components.NewHelpModel(80, 24),
		ready:         false,
		showLoading:   true,
	}
}

// SetProgram sets the program reference for sending messages
func (m *Model) SetProgram(program *tea.Program) {
	m.program = program
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadingView.Init(),
		func() tea.Msg {
			return ReposLoadingMsg{Message: "Authenticating with GitHub..."}
		},
		LoadReposCmd(m.ghClient, m.store, m.state.Username, m.program),
	)
}

// Update handles messages and updates the model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Calculate content area height
		// Tab bar: estimate 3 lines (border + content + border)
		// Status bar: 1 line
		// Blank line after tabs: 1 line
		tabsHeight := 3
		statusHeight := 1
		blankLineHeight := 1
		overhead := tabsHeight + statusHeight + blankLineHeight
		contentHeight := m.height - overhead

		// Enforce minimum height
		if contentHeight < 5 {
			contentHeight = 5
		}

		if !m.ready {
			// Initialize components on first window size message
			m.loadingView.SetSize(m.width, m.height)
			m.tabsView.SetWidth(m.width)
			m.listView = components.NewListModel(m.width, contentHeight)
			m.ready = true
		} else {
			// Update component sizes
			if m.loadingView != nil {
				m.loadingView.SetSize(m.width, m.height)
			}
			if m.tabsView != nil {
				m.tabsView.SetWidth(m.width)
			}
			if m.listView != nil {
				m.listView.SetSize(m.width, contentHeight)
			}
			if m.detailView != nil {
				m.detailView.SetSize(m.width, contentHeight)
			}
			if m.helpView != nil {
				m.helpView.SetSize(m.width, m.height)
			}
		}

	case tea.KeyMsg:
		// Tab navigation (only in list view)
		if m.state.CurrentView == models.ViewList {
			switch msg.String() {
			case "1", "2", "3", "4", "5", "6", "7", "8", "9":
				// Quick tab switch by number
				tabNum := int(msg.String()[0] - '0')
				if tabNum > 0 && tabNum <= len(m.lists)+1 {
					m.tabsView.SelectTab(tabNum - 1)
					m.switchToTab(tabNum - 1)
					return m, nil
				}
			case "tab":
				m.tabsView.NextTab()
				m.switchToTab(m.tabsView.ActiveTabIndex())
				return m, nil
			case "shift+tab":
				m.tabsView.PrevTab()
				m.switchToTab(m.tabsView.ActiveTabIndex())
				return m, nil
			case "shift+left", "[":
				// Previous page of tabs
				m.tabsView.PrevPage()
				return m, nil
			case "shift+right", "]":
				// Next page of tabs
				m.tabsView.NextPage()
				return m, nil
			}
		}

		// Global key bindings
		switch msg.String() {
		case "ctrl+c", "q":
			if m.state.CurrentView == models.ViewList {
				return m, tea.Quit
			}
			// In other views, 'q' goes back
			if msg.String() == "q" {
				return m.handleBack()
			}
		case "?":
			// Show help screen (from list view only)
			if m.state.CurrentView == models.ViewList {
				m.state.PushView(models.ViewHelp)
				return m, nil
			}
		}

	case ReposLoadingMsg:
		if m.loadingView != nil {
			m.loadingView.SetMessage(msg.Message)
		}

	case ReposProgressMsg:
		if m.loadingView != nil {
			m.loadingView.SetProgress(msg.Current, msg.Total)
		}

	case ReposLoadedMsg:
		m.state.Loading = false
		m.showLoading = false
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error loading repos: %v", msg.Err)
			return m, nil
		}
		m.allRepos = msg.Repos
		m.errorMsg = ""
		m.statusMsg = fmt.Sprintf("Loaded %d repositories", len(msg.Repos))

		// Sync GitHub Lists first, then load all lists
		return m, SyncGitHubListsCmd(m.ghClient, m.store, m.state.Username, m.program)

	case ListsSyncedMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Lists sync failed: %v", msg.Err)
			// Still try to load local lists even if sync failed
			return m, LoadListsCmd(m.store)
		}

		// Build status message based on sync results
		var statusParts []string

		// GitHub → Local sync
		if msg.ListsCreated > 0 || msg.ListsUpdated > 0 {
			statusParts = append(statusParts, fmt.Sprintf("Synced %d GitHub Lists (%d new, %d updated)",
				msg.ListsFetched, msg.ListsCreated, msg.ListsUpdated))
		} else if msg.ListsFetched > 0 {
			statusParts = append(statusParts, fmt.Sprintf("Synced %d GitHub Lists", msg.ListsFetched))
		}

		// Local → GitHub push
		if msg.ListsPushed > 0 {
			statusParts = append(statusParts, fmt.Sprintf("Pushed %d local lists to GitHub", msg.ListsPushed))
		}

		// Combine status parts
		if len(statusParts) > 0 {
			m.statusMsg = statusParts[0]
			if len(statusParts) > 1 {
				m.statusMsg += " • " + statusParts[1]
			}
		} else {
			m.statusMsg = "Lists sync complete"
		}

		// Display warnings if any
		if len(msg.Warnings) > 0 {
			m.statusMsg += fmt.Sprintf(" • %d warning(s)", len(msg.Warnings))
		}

		// Now load all lists (both synced and local)
		return m, LoadListsCmd(m.store)

	case ListsLoadedMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error loading lists: %v", msg.Err)
			// Still initialize with empty lists
			m.lists = []*storage.RepoList{}
		} else {
			m.lists = msg.Lists
			m.statusMsg = fmt.Sprintf("Loaded %d custom lists", len(msg.Lists))
		}

		// Organize repos by lists
		return m, OrganizeReposByListsCmd(m.store, m.allRepos, m.lists)

	case ReposByListLoadedMsg:
		m.reposByList = msg.ReposByList

		// Initialize tabs with lists and repo counts
		// Convert to interface{} for tabs component compatibility
		reposByListInterface := make(map[string][]interface{})
		for listID, repos := range m.reposByList {
			reposByListInterface[listID] = make([]interface{}, len(repos))
			for i, repo := range repos {
				reposByListInterface[listID][i] = repo
			}
		}
		m.tabsView.SetTabs(m.lists, reposByListInterface)

		// Update status with tab count
		totalTabs := len(m.lists) + 1 // +1 for "All Stars"
		m.statusMsg = fmt.Sprintf("Ready! %d tabs: All Stars (%d repos)", totalTabs, len(m.reposByList["all-stars"]))

		// Set list view to show "All Stars" by default
		if repos, ok := m.reposByList["all-stars"]; ok {
			if m.listView != nil {
				m.listView.SetRepos(repos)
			}
		}

	case TagAddedMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error adding tag: %v", msg.Err)
		} else {
			m.statusMsg = fmt.Sprintf("Tag '%s' added", msg.Tag)
			// Update the repo in our list
			m.updateRepoMetadata(msg.RepoID)
		}

	case TagRemovedMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error removing tag: %v", msg.Err)
		} else {
			m.statusMsg = fmt.Sprintf("Tag '%s' removed", msg.Tag)
			m.updateRepoMetadata(msg.RepoID)
		}

	case NoteUpdatedMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error updating note: %v", msg.Err)
		} else {
			m.statusMsg = "Note updated"
			m.updateRepoMetadata(msg.RepoID)
		}

	case ReviewToggledMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error toggling review: %v", msg.Err)
		} else {
			m.statusMsg = fmt.Sprintf("Review status: %s", msg.Status.String())
			m.updateRepoMetadata(msg.RepoID)
		}

	case RepoAddedToListMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error adding to list: %v", msg.Err)
		} else {
			m.statusMsg = "Added to list"
			// Reload lists and reorganize repos
			return m, tea.Batch(
				LoadListsCmd(m.store),
				OrganizeReposByListsCmd(m.store, m.allRepos, m.lists),
			)
		}

	case RepoRemovedFromListMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error removing from list: %v", msg.Err)
		} else {
			m.statusMsg = "Removed from list"
			// Reload lists and reorganize repos
			return m, tea.Batch(
				LoadListsCmd(m.store),
				OrganizeReposByListsCmd(m.store, m.allRepos, m.lists),
			)
		}

	case ListCreatedMsg:
		if msg.Err != nil {
			m.errorMsg = fmt.Sprintf("Error creating list: %v", msg.Err)
		} else {
			m.statusMsg = fmt.Sprintf("Created list '%s'", msg.List.Name)

			// Add the pending repo to the new list if there is one
			var batchCmds []tea.Cmd
			if m.pendingRepoIDForNewList != 0 {
				batchCmds = append(batchCmds, AddRepoToListCmd(m.store, m.pendingRepoIDForNewList, msg.List.ID))
				m.pendingRepoIDForNewList = 0 // Reset
			}

			// Reload lists and reorganize repos
			batchCmds = append(batchCmds,
				LoadListsCmd(m.store),
				OrganizeReposByListsCmd(m.store, m.allRepos, m.lists),
			)

			return m, tea.Batch(batchCmds...)
		}

	case ViewChangeMsg:
		m.state.PushView(models.ViewState(msg))
		return m, nil

	case BackMsg:
		return m.handleBack()
	}

	// If loading screen is visible, delegate to it for spinner animation
	if m.showLoading && m.loadingView != nil {
		_, cmd := m.loadingView.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	// Delegate to current view
	var cmd tea.Cmd
	switch m.state.CurrentView {
	case models.ViewList:
		if m.listView != nil {
			cmd = m.listView.Update(msg)

			// Check if user selected a repo
			if selectedRepo := m.listView.SelectedRepo(); selectedRepo != nil {
				// Calculate content height for detail view
				tabsHeight := 3
				statusHeight := 1
				blankLineHeight := 1
				overhead := tabsHeight + statusHeight + blankLineHeight
				contentHeight := m.height - overhead
				if contentHeight < 5 {
					contentHeight = 5
				}

				m.detailView = components.NewDetailModel(selectedRepo, m.width, contentHeight)

				// Set lists information in detail view
				repoLists, err := m.store.GetListsForRepo(selectedRepo.ID())
				if err == nil {
					m.detailView.SetLists(m.lists, repoLists)
				}

				m.state.PushView(models.ViewDetail)
			}
		}

	case models.ViewDetail:
		if m.detailView != nil {
			cmd = m.detailView.Update(msg)

			// Check for commands from detail view
			if detailCmd := m.detailView.GetCommand(); detailCmd != nil {
				switch detailCmd.Type {
				case "add_tag":
					cmds = append(cmds, AddTagCmd(m.store, detailCmd.RepoID, detailCmd.Value))
				case "update_note":
					cmds = append(cmds, UpdateNoteCmd(m.store, detailCmd.RepoID, detailCmd.Value))
				case "toggle_review":
					cmds = append(cmds, ToggleReviewCmd(m.store, detailCmd.RepoID))
				case "add_to_list":
					cmds = append(cmds, AddRepoToListCmd(m.store, detailCmd.RepoID, detailCmd.Value))
				case "remove_from_list":
					cmds = append(cmds, RemoveRepoFromListCmd(m.store, detailCmd.RepoID, detailCmd.Value))
				case "create_list":
					// Create list, then add repo to it when we get the ListCreatedMsg
					m.pendingRepoIDForNewList = detailCmd.RepoID
					cmds = append(cmds, CreateListCmd(m.store, detailCmd.Name, detailCmd.Desc, detailCmd.Color))
				}
			}

			// Check if user wants to go back
			if m.detailView.ShouldGoBack() {
				return m.handleBack()
			}
		}

	case models.ViewHelp:
		if m.helpView != nil {
			cmd = m.helpView.Update(msg)

			// Check if user wants to go back
			if m.helpView.ShouldGoBack() {
				return m.handleBack()
			}
		}
	}

	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// View renders the UI
func (m *Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Show loading screen if repos are being loaded
	if m.showLoading && m.loadingView != nil {
		return m.loadingView.View()
	}

	// Measure components
	var tabsRendered string

	if m.state.CurrentView == models.ViewList && m.tabsView != nil {
		tabsRendered, _ = m.tabsView.View()
	}

	// Render current view
	var content string
	switch m.state.CurrentView {
	case models.ViewList:
		if m.listView != nil {
			content = m.listView.View()
		}
	case models.ViewDetail:
		if m.detailView != nil {
			content = m.detailView.View()
		}
	case models.ViewHelp:
		if m.helpView != nil {
			// Help view is full-screen, return it directly without status bar
			return m.helpView.View()
		}
	default:
		content = "Unknown view"
	}

	// Render status bar
	statusBar := m.renderStatusBar()

	// Assemble layout using strings.Join
	var parts []string
	if tabsRendered != "" {
		parts = append(parts, tabsRendered, "", content) // Empty string = blank line
	} else {
		parts = append(parts, content)
	}
	parts = append(parts, statusBar)

	return strings.Join(parts, "\n")
}

// renderStatusBar renders the status bar
func (m *Model) renderStatusBar() string {
	if m.errorMsg != "" {
		return fmt.Sprintf("Error: %s", m.errorMsg)
	}
	if m.statusMsg != "" {
		return m.statusMsg
	}
	if m.state.Loading {
		return "Loading..."
	}
	return "Press ? for help, q to quit • Cache refreshes every 6 hours"
}

// handleBack handles navigation back
func (m *Model) handleBack() (tea.Model, tea.Cmd) {
	if m.state.PopView() {
		return m, nil
	}
	// If no view to go back to, quit
	return m, tea.Quit
}

// updateRepoMetadata refreshes metadata for a specific repo
func (m *Model) updateRepoMetadata(repoID int64) {
	// Find the repo and update its metadata
	for _, repo := range m.allRepos {
		if repo.ID() == repoID {
			// Fetch updated metadata
			meta, err := m.store.GetMetadata(repoID)
			if err == nil {
				repo.Metadata = meta
			}
			break
		}
	}

	// Refresh views
	if m.listView != nil {
		m.listView.SetRepos(m.allRepos)
	}
}

// switchToTab switches the active tab and updates the list view
func (m *Model) switchToTab(index int) {
	activeTab := m.tabsView.ActiveTab()
	if activeTab.ListID == "" {
		return
	}

	m.currentListID = activeTab.ListID

	// Update list view with repos from this list
	if repos, ok := m.reposByList[activeTab.ListID]; ok {
		if m.listView != nil {
			m.listView.SetRepos(repos)
		}
	}
}
