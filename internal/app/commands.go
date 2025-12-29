package app

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/ethanolivertroy/gogoghstars/internal/github"
	"github.com/ethanolivertroy/gogoghstars/internal/models"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
	"github.com/ethanolivertroy/gogoghstars/internal/sync"
)

// LoadReposCmd loads all starred repositories from GitHub with progress updates
// Uses cache if data is less than 6 hours old
func LoadReposCmd(ghClient *github.Client, store storage.Storage, username string, program *tea.Program) tea.Cmd {
	return func() tea.Msg {
		var allRepos []*github.StarredRepo
		var fromCache bool

		// Check cache first
		cacheAge, err := store.GetCacheAge(username)
		if err == nil {
			// Cache exists, check if it's fresh (less than 6 hours old)
			age := time.Now().Unix() - cacheAge
			if age < 6*60*60 { // 6 hours in seconds
				// Try to load from cache
				if program != nil {
					program.Send(ReposLoadingMsg{Message: "Loading from cache..."})
				}

				cachedData, err := store.GetCachedRepos(username)
				if err == nil {
					if err := json.Unmarshal(cachedData, &allRepos); err == nil {
						fromCache = true
						if program != nil {
							hoursAgo := age / 3600
							minutesAgo := (age % 3600) / 60
							var ageStr string
							if hoursAgo > 0 {
								ageStr = fmt.Sprintf("%dh %dm ago", hoursAgo, minutesAgo)
							} else {
								ageStr = fmt.Sprintf("%dm ago", minutesAgo)
							}
							program.Send(ReposLoadingMsg{Message: fmt.Sprintf("Loaded from cache (%s)", ageStr)})
						}
					}
				}
			}
		}

		// If not from cache, fetch from GitHub
		if !fromCache {
			if program != nil {
				program.Send(ReposLoadingMsg{Message: "Fetching from GitHub API..."})
			}

			page := 1
			for {
				repos, hasMore, err := ghClient.FetchStarredRepos(username, page)
				if err != nil {
					return ReposLoadedMsg{Err: err}
				}

				allRepos = append(allRepos, repos...)

				// Send progress update
				if program != nil {
					program.Send(ReposProgressMsg{
						Current: len(allRepos),
						Total:   0, // Will update on completion
					})
				}

				if !hasMore {
					break
				}

				page++
			}

			// Update with final count
			if program != nil {
				program.Send(ReposProgressMsg{
					Current: len(allRepos),
					Total:   len(allRepos),
				})
			}

			// Cache the results
			if cachedData, err := json.Marshal(allRepos); err == nil {
				store.SetCachedRepos(username, cachedData)
			}
		}

		if program != nil {
			program.Send(ReposLoadingMsg{Message: "Fetching node IDs..."})
		}

		// Fetch GraphQL node IDs for all starred repos
		var nodeIDMappings []github.RepoNodeIDMapping
		if ghClient.GraphQL() != nil {
			nodeIDMappings, err = ghClient.GraphQL().FetchStarredRepoNodeIDs(username)
			if err != nil {
				// Don't fail completely if node ID fetch fails
				// Just log and continue without node IDs
				if program != nil {
					program.Send(ReposLoadingMsg{Message: fmt.Sprintf("Warning: Failed to fetch node IDs: %v", err)})
				}
			}
		}

		if program != nil {
			program.Send(ReposLoadingMsg{Message: "Loading metadata..."})
		}

		// Get repo IDs
		ids := make([]int64, len(allRepos))
		for i, repo := range allRepos {
			ids[i] = repo.ID
		}

		// Fetch metadata for all repos
		metadataMap, err := store.GetMetadataByRepoIDs(ids)
		if err != nil {
			return ReposLoadedMsg{Err: err}
		}

		// Update metadata with node IDs
		if len(nodeIDMappings) > 0 {
			for _, mapping := range nodeIDMappings {
				meta, exists := metadataMap[mapping.RepoID]
				if !exists {
					meta = storage.NewMetadata(mapping.RepoID)
					metadataMap[mapping.RepoID] = meta
				}
				if meta.GitHubNodeID != mapping.NodeID {
					meta.GitHubNodeID = mapping.NodeID
					// Save updated metadata with node ID
					store.SetMetadata(meta)
				}
			}
		}

		// Combine GitHub data with metadata
		repos := make([]*models.Repo, len(allRepos))
		for i, ghRepo := range allRepos {
			meta := metadataMap[ghRepo.ID]
			repos[i] = models.NewRepo(ghRepo, meta)
		}

		return ReposLoadedMsg{Repos: repos}
	}
}

// AddTagCmd adds a tag to a repository
func AddTagCmd(store storage.Storage, repoID int64, tag string) tea.Cmd {
	return func() tea.Msg {
		err := store.AddTag(repoID, tag)
		return TagAddedMsg{
			RepoID: repoID,
			Tag:    tag,
			Err:    err,
		}
	}
}

// RemoveTagCmd removes a tag from a repository
func RemoveTagCmd(store storage.Storage, repoID int64, tag string) tea.Cmd {
	return func() tea.Msg {
		err := store.RemoveTag(repoID, tag)
		return TagRemovedMsg{
			RepoID: repoID,
			Tag:    tag,
			Err:    err,
		}
	}
}

// UpdateNoteCmd updates a note for a repository
func UpdateNoteCmd(store storage.Storage, repoID int64, note string) tea.Cmd {
	return func() tea.Msg {
		err := store.SetNote(repoID, note)
		return NoteUpdatedMsg{
			RepoID: repoID,
			Err:    err,
		}
	}
}

// ToggleReviewCmd toggles the review status for a repository
func ToggleReviewCmd(store storage.Storage, repoID int64) tea.Cmd {
	return func() tea.Msg {
		// Get current status
		currentStatus, err := store.GetReviewStatus(repoID)
		if err != nil {
			return ReviewToggledMsg{
				RepoID: repoID,
				Err:    err,
			}
		}

		// Toggle status
		var newStatus storage.ReviewStatus
		switch currentStatus {
		case storage.ReviewStatusNone:
			newStatus = storage.ReviewStatusToReview
		case storage.ReviewStatusToReview:
			newStatus = storage.ReviewStatusReviewed
		case storage.ReviewStatusReviewed:
			newStatus = storage.ReviewStatusNone
		}

		// Update status
		err = store.SetReviewStatus(repoID, newStatus)
		return ReviewToggledMsg{
			RepoID: repoID,
			Status: newStatus,
			Err:    err,
		}
	}
}

// LoadListsCmd loads all user-defined lists
func LoadListsCmd(store storage.Storage) tea.Cmd {
	return func() tea.Msg {
		lists, err := store.GetLists()
		return ListsLoadedMsg{
			Lists: lists,
			Err:   err,
		}
	}
}

// OrganizeReposByListsCmd organizes repos by their list memberships
func OrganizeReposByListsCmd(store storage.Storage, repos []*models.Repo, lists []*storage.RepoList) tea.Cmd {
	return func() tea.Msg {
		reposByList := make(map[string][]*models.Repo)

		// All stars tab - contains all repos
		reposByList["all-stars"] = repos

		// For each list, filter repos that belong to it
		for _, list := range lists {
			listRepos := []*models.Repo{}
			repoIDs, err := store.GetReposForList(list.ID)
			if err != nil {
				continue
			}

			// Build map of repo IDs for quick lookup
			repoIDMap := make(map[int64]bool)
			for _, id := range repoIDs {
				repoIDMap[id] = true
			}

			// Filter repos
			for _, repo := range repos {
				if repoIDMap[repo.ID()] {
					listRepos = append(listRepos, repo)
				}
			}

			reposByList[list.ID] = listRepos
		}

		return ReposByListLoadedMsg{
			ReposByList: reposByList,
		}
	}
}

// CreateListCmd creates a new list
func CreateListCmd(store storage.Storage, name, description, color string) tea.Cmd {
	return func() tea.Msg {
		list, err := store.CreateList(name, description, color)
		return ListCreatedMsg{
			List: list,
			Err:  err,
		}
	}
}

// UpdateListCmd updates an existing list
func UpdateListCmd(store storage.Storage, list *storage.RepoList) tea.Cmd {
	return func() tea.Msg {
		err := store.UpdateList(list)
		return ListUpdatedMsg{
			List: list,
			Err:  err,
		}
	}
}

// DeleteListCmd deletes a list
func DeleteListCmd(store storage.Storage, listID string) tea.Cmd {
	return func() tea.Msg {
		err := store.DeleteList(listID)
		return ListDeletedMsg{
			ListID: listID,
			Err:    err,
		}
	}
}

// AddRepoToListCmd adds a repository to a list
func AddRepoToListCmd(store storage.Storage, repoID int64, listID string) tea.Cmd {
	return func() tea.Msg {
		err := store.AddRepoToList(repoID, listID)
		return RepoAddedToListMsg{
			RepoID: repoID,
			ListID: listID,
			Err:    err,
		}
	}
}

// RemoveRepoFromListCmd removes a repository from a list
func RemoveRepoFromListCmd(store storage.Storage, repoID int64, listID string) tea.Cmd {
	return func() tea.Msg {
		err := store.RemoveRepoFromList(repoID, listID)
		return RepoRemovedFromListMsg{
			RepoID: repoID,
			ListID: listID,
			Err:    err,
		}
	}
}

// SyncGitHubListsCmd syncs GitHub Lists to local storage
func SyncGitHubListsCmd(ghClient *github.Client, store storage.Storage, username string, program *tea.Program) tea.Cmd {
	return func() tea.Msg {
		// Send loading message
		if program != nil {
			program.Send(ReposLoadingMsg{Message: "Syncing GitHub Lists..."})
		}

		// Import the sync package here to avoid initialization cycle
		syncResult, err := sync.SyncGitHubLists(ghClient, store, username)

		if err != nil {
			return ListsSyncedMsg{Err: err}
		}

		return ListsSyncedMsg{
			ListsFetched:    syncResult.ListsFetched,
			ListsCreated:    syncResult.ListsCreated,
			ListsUpdated:    syncResult.ListsUpdated,
			MembershipsSync: syncResult.MembershipsSync,
			ListsPushed:     syncResult.ListsPushed,
			Warnings:        syncResult.Warnings,
			Err:             nil,
		}
	}
}
