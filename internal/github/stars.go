package github

import (
	"fmt"

	"github.com/google/go-github/v57/github"
)

const (
	// PerPage is the number of starred repos to fetch per page (max 100)
	PerPage = 100
)

// FetchStarredRepos fetches a single page of starred repositories
func (c *Client) FetchStarredRepos(username string, page int) ([]*StarredRepo, bool, error) {
	opts := &github.ActivityListStarredOptions{
		ListOptions: github.ListOptions{
			Page:    page,
			PerPage: PerPage,
		},
	}

	// Fetch starred repositories
	starred, resp, err := c.client.Activity.ListStarred(c.ctx, username, opts)
	if err != nil {
		return nil, false, fmt.Errorf("failed to fetch starred repos: %w", err)
	}

	// Convert to our internal type
	repos := make([]*StarredRepo, 0, len(starred))
	for _, s := range starred {
		repo := convertToStarredRepo(s)
		repos = append(repos, repo)
	}

	// Check if there are more pages
	hasMore := resp.NextPage > 0

	return repos, hasMore, nil
}

// FetchAllStarredRepos fetches all starred repositories for a user
func (c *Client) FetchAllStarredRepos(username string) ([]*StarredRepo, error) {
	var allRepos []*StarredRepo
	page := 1

	for {
		repos, hasMore, err := c.FetchStarredRepos(username, page)
		if err != nil {
			return nil, err
		}

		allRepos = append(allRepos, repos...)

		if !hasMore {
			break
		}

		page++
	}

	return allRepos, nil
}

// convertToStarredRepo converts a GitHub StarredRepository to our internal type
func convertToStarredRepo(s *github.StarredRepository) *StarredRepo {
	if s == nil || s.Repository == nil {
		return nil
	}

	repo := s.Repository
	starred := &StarredRepo{
		ID:       safeInt64(repo.ID),
		Name:     safeString(repo.Name),
		FullName: safeString(repo.FullName),
		Language: safeString(repo.Language),
		URL:      safeString(repo.URL),
		HTMLURL:  safeString(repo.HTMLURL),
	}

	// Description can be nil
	if repo.Description != nil {
		starred.Description = *repo.Description
	}

	// Stars count
	if repo.StargazersCount != nil {
		starred.StarsCount = *repo.StargazersCount
	}

	// Topics
	if repo.Topics != nil {
		starred.Topics = repo.Topics
	} else {
		starred.Topics = []string{}
	}

	// Last updated
	if repo.UpdatedAt != nil {
		starred.LastUpdated = repo.UpdatedAt.Time
	}

	// Archived status
	if repo.Archived != nil {
		starred.IsArchived = *repo.Archived
	}

	// Starred at timestamp
	if s.StarredAt != nil {
		starred.StarredAt = s.StarredAt.Time
	}

	return starred
}

// Helper functions to safely extract values from pointers

func safeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func safeInt64(i *int64) int64 {
	if i == nil {
		return 0
	}
	return *i
}
