package sync

import "github.com/ethanolivertroy/gogoghstars/internal/storage"

// SyncResult contains the results of a GitHub Lists sync operation
type SyncResult struct {
	// Sync statistics (GitHub → Local)
	ListsFetched    int // Number of lists fetched from GitHub
	ListsCreated    int // Number of new lists created locally from GitHub
	ListsUpdated    int // Number of existing lists updated from GitHub
	ListsUnchanged  int // Number of lists that didn't need updates
	MembershipsSync int // Number of repo memberships synced

	// Push statistics (Local → GitHub)
	ListsPushed          int // Number of local lists pushed to GitHub
	ListsPushFailed      int // Number of lists that failed to push
	MembershipsPushed    int // Number of membership changes pushed

	// Lists by category
	GitHubLists []*storage.RepoList // Lists fetched from GitHub
	LocalLists  []*storage.RepoList // Lists that exist only locally

	// Errors and warnings
	Errors   []error  // Critical errors that occurred
	Warnings []string // Non-critical warnings
}

// NewSyncResult creates a new SyncResult with default values
func NewSyncResult() *SyncResult {
	return &SyncResult{
		GitHubLists: make([]*storage.RepoList, 0),
		LocalLists:  make([]*storage.RepoList, 0),
		Errors:      make([]error, 0),
		Warnings:    make([]string, 0),
	}
}

// AddError adds an error to the sync result
func (r *SyncResult) AddError(err error) {
	if err != nil {
		r.Errors = append(r.Errors, err)
	}
}

// AddWarning adds a warning to the sync result
func (r *SyncResult) AddWarning(warning string) {
	if warning != "" {
		r.Warnings = append(r.Warnings, warning)
	}
}

// HasErrors returns true if there are any errors
func (r *SyncResult) HasErrors() bool {
	return len(r.Errors) > 0
}

// HasWarnings returns true if there are any warnings
func (r *SyncResult) HasWarnings() bool {
	return len(r.Warnings) > 0
}

// Summary returns a human-readable summary of the sync result
func (r *SyncResult) Summary() string {
	if r.HasErrors() {
		return "Sync failed with errors"
	}

	if r.ListsCreated > 0 || r.ListsUpdated > 0 {
		return "Sync completed with changes"
	}

	return "Sync completed - all up to date"
}
