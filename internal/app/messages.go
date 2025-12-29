package app

import (
	"github.com/ethanolivertroy/gogoghstars/internal/models"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
)

// Message types for Bubble Tea

// LoadReposMsg triggers loading of starred repos
type LoadReposMsg struct{}

// ReposLoadedMsg is sent when repos have been loaded
type ReposLoadedMsg struct {
	Repos []*models.Repo
	Err   error
}

// AddTagMsg triggers adding a tag to a repo
type AddTagMsg struct {
	RepoID int64
	Tag    string
}

// TagAddedMsg is sent when a tag has been added
type TagAddedMsg struct {
	RepoID int64
	Tag    string
	Err    error
}

// RemoveTagMsg triggers removing a tag from a repo
type RemoveTagMsg struct {
	RepoID int64
	Tag    string
}

// TagRemovedMsg is sent when a tag has been removed
type TagRemovedMsg struct {
	RepoID int64
	Tag    string
	Err    error
}

// UpdateNoteMsg triggers updating a note for a repo
type UpdateNoteMsg struct {
	RepoID int64
	Note   string
}

// NoteUpdatedMsg is sent when a note has been updated
type NoteUpdatedMsg struct {
	RepoID int64
	Err    error
}

// ToggleReviewMsg triggers toggling review status
type ToggleReviewMsg struct {
	RepoID int64
}

// ReviewToggledMsg is sent when review status has been toggled
type ReviewToggledMsg struct {
	RepoID int64
	Status storage.ReviewStatus
	Err    error
}

// SearchQueryMsg triggers a search/filter
type SearchQueryMsg string

// FilterUpdateMsg contains filtered repos
type FilterUpdateMsg struct {
	Repos []*models.Repo
}

// ViewChangeMsg triggers a view change
type ViewChangeMsg models.ViewState

// BackMsg triggers navigation back
type BackMsg struct{}

// ErrorMsg represents an error
type ErrorMsg struct {
	Err error
}

// SuccessMsg represents a success message
type SuccessMsg string

// LoadingMsg indicates loading state
type LoadingMsg bool

// ReposLoadingMsg indicates repos are being loaded
type ReposLoadingMsg struct {
	Message string
}

// ReposProgressMsg reports progress of repo loading
type ReposProgressMsg struct {
	Current int
	Total   int
}

// List-related messages

// ListsLoadedMsg is sent when lists have been loaded
type ListsLoadedMsg struct {
	Lists []*storage.RepoList
	Err   error
}

// ReposByListLoadedMsg contains repos organized by list
type ReposByListLoadedMsg struct {
	ReposByList map[string][]*models.Repo
}

// CreateListMsg triggers creating a new list
type CreateListMsg struct {
	Name        string
	Description string
	Color       string
}

// ListCreatedMsg is sent when a list has been created
type ListCreatedMsg struct {
	List *storage.RepoList
	Err  error
}

// UpdateListMsg triggers updating a list
type UpdateListMsg struct {
	List *storage.RepoList
}

// ListUpdatedMsg is sent when a list has been updated
type ListUpdatedMsg struct {
	List *storage.RepoList
	Err  error
}

// DeleteListMsg triggers deleting a list
type DeleteListMsg struct {
	ListID string
}

// ListDeletedMsg is sent when a list has been deleted
type ListDeletedMsg struct {
	ListID string
	Err    error
}

// AddRepoToListMsg triggers adding a repo to a list
type AddRepoToListMsg struct {
	RepoID int64
	ListID string
}

// RepoAddedToListMsg is sent when a repo has been added to a list
type RepoAddedToListMsg struct {
	RepoID int64
	ListID string
	Err    error
}

// RemoveRepoFromListMsg triggers removing a repo from a list
type RemoveRepoFromListMsg struct {
	RepoID int64
	ListID string
}

// RepoRemovedFromListMsg is sent when a repo has been removed from a list
type RepoRemovedFromListMsg struct {
	RepoID int64
	ListID string
	Err    error
}

// TabChangedMsg is sent when the active tab changes
type TabChangedMsg struct {
	TabIndex int
	ListID   string
}

// GitHub Lists sync messages

// ListsSyncStartedMsg is sent when GitHub Lists sync begins
type ListsSyncStartedMsg struct {
	Message string
}

// ListsSyncProgressMsg reports progress of GitHub Lists sync
type ListsSyncProgressMsg struct {
	Current int
	Total   int
	Message string
}

// ListsSyncedMsg is sent when GitHub Lists sync is complete
type ListsSyncedMsg struct {
	ListsFetched    int
	ListsCreated    int
	ListsUpdated    int
	MembershipsSync int
	ListsPushed     int
	Warnings        []string
	Err             error
}
