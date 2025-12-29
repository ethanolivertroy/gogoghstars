package models

import "time"

// ViewState represents the current view in the application
type ViewState int

const (
	// ViewList is the main list view showing all repos
	ViewList ViewState = iota
	// ViewDetail is the detail view for a single repo
	ViewDetail
	// ViewSearch is the search overlay
	ViewSearch
	// ViewHelp is the help screen
	ViewHelp
)

// String returns the string representation of ViewState
func (v ViewState) String() string {
	switch v {
	case ViewList:
		return "list"
	case ViewDetail:
		return "detail"
	case ViewSearch:
		return "search"
	case ViewHelp:
		return "help"
	default:
		return "unknown"
	}
}

// AppState holds the global application state
type AppState struct {
	CurrentView ViewState
	ViewStack   []ViewState // For navigation history
	Username    string
	LastSync    time.Time
	Loading     bool
	Error       error
}

// NewAppState creates a new application state with default values
func NewAppState() *AppState {
	return &AppState{
		CurrentView: ViewList,
		ViewStack:   []ViewState{},
		Loading:     false,
	}
}

// PushView pushes a new view onto the stack and sets it as current
func (s *AppState) PushView(view ViewState) {
	s.ViewStack = append(s.ViewStack, s.CurrentView)
	s.CurrentView = view
}

// PopView pops the last view from the stack and sets it as current
// Returns false if the stack is empty
func (s *AppState) PopView() bool {
	if len(s.ViewStack) == 0 {
		return false
	}

	lastIdx := len(s.ViewStack) - 1
	s.CurrentView = s.ViewStack[lastIdx]
	s.ViewStack = s.ViewStack[:lastIdx]
	return true
}
