package github

import (
	"fmt"

	"github.com/shurcooL/githubv4"
)

// FetchUserLists fetches all GitHub Lists for a user with pagination
func (c *GraphQLClient) FetchUserLists(username string) ([]LocalGitHubList, error) {
	var allLists []LocalGitHubList
	var cursor *githubv4.String

	for {
		var query UserListsQuery

		variables := map[string]interface{}{
			"login": githubv4.String(username),
			"first": githubv4.Int(20), // Fetch 20 lists per page
			"after": cursor,
		}

		err := c.client.Query(c.ctx, &query, variables)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch user lists: %w", err)
		}

		// Convert to local format
		for _, list := range query.User.Lists.Nodes {
			allLists = append(allLists, list.ToLocalFormat())
		}

		// Check if there are more pages
		if !query.User.Lists.PageInfo.HasNextPage {
			break
		}

		cursor = &query.User.Lists.PageInfo.EndCursor
	}

	return allLists, nil
}

// FetchListItems fetches all repositories in a specific GitHub List
func (c *GraphQLClient) FetchListItems(listID string) ([]int64, error) {
	var allRepoIDs []int64
	var cursor *githubv4.String

	for {
		var query ListItemsQuery

		variables := map[string]interface{}{
			"id":    githubv4.ID(listID),
			"first": githubv4.Int(50), // Fetch 50 items per page
			"after": cursor,
		}

		err := c.client.Query(c.ctx, &query, variables)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch list items: %w", err)
		}

		// Extract repository database IDs
		for _, item := range query.Node.UserList.Items.Nodes {
			repoID := int64(item.Repository.DatabaseID)
			if repoID != 0 {
				allRepoIDs = append(allRepoIDs, repoID)
			}
		}

		// Check if there are more pages
		if !query.Node.UserList.Items.PageInfo.HasNextPage {
			break
		}

		cursor = &query.Node.UserList.Items.PageInfo.EndCursor
	}

	return allRepoIDs, nil
}

// FetchStarredRepoNodeIDs fetches node IDs for all starred repositories
func (c *GraphQLClient) FetchStarredRepoNodeIDs(username string) ([]RepoNodeIDMapping, error) {
	var allMappings []RepoNodeIDMapping
	var cursor *githubv4.String

	for {
		var query StarredReposQuery

		variables := map[string]interface{}{
			"login": githubv4.String(username),
			"first": githubv4.Int(100), // Fetch 100 repos per page
			"after": cursor,
		}

		err := c.client.Query(c.ctx, &query, variables)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch starred repos node IDs: %w", err)
		}

		// Extract mappings
		for _, node := range query.User.StarredRepositories.Nodes {
			repoID := int64(node.DatabaseID)
			nodeID := node.ID.(string)
			if repoID != 0 && nodeID != "" {
				allMappings = append(allMappings, RepoNodeIDMapping{
					RepoID: repoID,
					NodeID: nodeID,
				})
			}
		}

		// Check if there are more pages
		if !query.User.StarredRepositories.PageInfo.HasNextPage {
			break
		}

		cursor = &query.User.StarredRepositories.PageInfo.EndCursor
	}

	return allMappings, nil
}

// CreateGitHubList creates a new GitHub List
func (c *GraphQLClient) CreateGitHubList(name, description string, isPrivate bool) (string, error) {
	var mutation CreateUserListMutation

	input := CreateUserListInput{
		Name:        githubv4.String(name),
		Description: githubv4.String(description),
		IsPrivate:   githubv4.Boolean(isPrivate),
	}

	err := c.client.Mutate(c.ctx, &mutation, input, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create GitHub List: %w", err)
	}

	return mutation.CreateUserList.List.ID.(string), nil
}

// UpdateGitHubList updates an existing GitHub List
func (c *GraphQLClient) UpdateGitHubList(listID, name, description string) error {
	var mutation UpdateUserListMutation

	input := UpdateUserListInput{
		ListID:      githubv4.ID(listID),
		Name:        githubv4.String(name),
		Description: githubv4.String(description),
	}

	err := c.client.Mutate(c.ctx, &mutation, input, nil)
	if err != nil {
		return fmt.Errorf("failed to update GitHub List: %w", err)
	}

	return nil
}

// DeleteGitHubList deletes a GitHub List
func (c *GraphQLClient) DeleteGitHubList(listID string) error {
	var mutation DeleteUserListMutation

	input := DeleteUserListInput{
		ListID: githubv4.ID(listID),
	}

	err := c.client.Mutate(c.ctx, &mutation, input, nil)
	if err != nil {
		return fmt.Errorf("failed to delete GitHub List: %w", err)
	}

	return nil
}

// AddReposToGitHubList adds repositories to a GitHub List
func (c *GraphQLClient) AddReposToGitHubList(listID string, repoNodeIDs []string) error {
	if len(repoNodeIDs) == 0 {
		return nil // Nothing to add
	}

	var mutation AddRepoToListMutation

	// Convert string node IDs to githubv4.ID
	nodeIDs := make([]githubv4.ID, len(repoNodeIDs))
	for i, id := range repoNodeIDs {
		nodeIDs[i] = githubv4.ID(id)
	}

	input := AddStarToUserListInput{
		ListID:         githubv4.ID(listID),
		StarredRepoIDs: nodeIDs,
	}

	err := c.client.Mutate(c.ctx, &mutation, input, nil)
	if err != nil {
		return fmt.Errorf("failed to add repos to GitHub List: %w", err)
	}

	return nil
}

// RemoveReposFromGitHubList removes repositories from a GitHub List
func (c *GraphQLClient) RemoveReposFromGitHubList(listID string, repoNodeIDs []string) error {
	if len(repoNodeIDs) == 0 {
		return nil // Nothing to remove
	}

	var mutation RemoveRepoFromListMutation

	// Convert string node IDs to githubv4.ID
	nodeIDs := make([]githubv4.ID, len(repoNodeIDs))
	for i, id := range repoNodeIDs {
		nodeIDs[i] = githubv4.ID(id)
	}

	input := RemoveStarFromUserListInput{
		ListID:         githubv4.ID(listID),
		StarredRepoIDs: nodeIDs,
	}

	err := c.client.Mutate(c.ctx, &mutation, input, nil)
	if err != nil {
		return fmt.Errorf("failed to remove repos from GitHub List: %w", err)
	}

	return nil
}
