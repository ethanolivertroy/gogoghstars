package github

import (
	"time"

	"github.com/shurcooL/githubv4"
)

// GitHubList represents a user's GitHub List
type GitHubList struct {
	ID          githubv4.ID
	Name        githubv4.String
	Description githubv4.String
	Slug        githubv4.String
	IsPrivate   githubv4.Boolean
	CreatedAt   githubv4.DateTime
	UpdatedAt   githubv4.DateTime
	Items       struct {
		TotalCount githubv4.Int
	} `graphql:"items(first: 0)"`
}

// ListItem represents a repository in a GitHub List
type ListItem struct {
	Repository struct {
		ID            githubv4.ID
		NameWithOwner githubv4.String
		Name          githubv4.String
		Owner         struct {
			Login githubv4.String
		}
		Description       githubv4.String
		StargazerCount    githubv4.Int
		PrimaryLanguage   *Language
		URL               githubv4.String
		HomepageURL       githubv4.String
		IsPrivate         githubv4.Boolean
		IsFork            githubv4.Boolean
		IsArchived        githubv4.Boolean
		PushedAt          *githubv4.DateTime
		CreatedAt         githubv4.DateTime
		UpdatedAt         githubv4.DateTime
		DatabaseID        githubv4.Int // This is the int64 ID we use locally
	} `graphql:"... on Repository"`
}

// Language represents a repository's primary language
type Language struct {
	Name  githubv4.String
	Color githubv4.String
}

// UserListsQuery is the GraphQL query for fetching user lists
type UserListsQuery struct {
	User struct {
		Lists struct {
			TotalCount githubv4.Int
			PageInfo   struct {
				HasNextPage githubv4.Boolean
				EndCursor   githubv4.String
			}
			Nodes []GitHubList
		} `graphql:"lists(first: $first, after: $after)"`
	} `graphql:"user(login: $login)"`
}

// ListItemsQuery is the GraphQL query for fetching items in a specific list
type ListItemsQuery struct {
	Node struct {
		UserList struct {
			Items struct {
				TotalCount githubv4.Int
				PageInfo   struct {
					HasNextPage githubv4.Boolean
					EndCursor   githubv4.String
				}
				Nodes []ListItem
			} `graphql:"items(first: $first, after: $after)"`
		} `graphql:"... on UserList"`
	} `graphql:"node(id: $id)"`
}

// ToLocalFormat converts a GitHubList to a simplified struct for local use
func (l *GitHubList) ToLocalFormat() LocalGitHubList {
	return LocalGitHubList{
		ID:          l.ID.(string),
		Name:        string(l.Name),
		Description: string(l.Description),
		Slug:        string(l.Slug),
		IsPrivate:   bool(l.IsPrivate),
		CreatedAt:   l.CreatedAt.Time,
		UpdatedAt:   l.UpdatedAt.Time,
		ItemCount:   int(l.Items.TotalCount),
	}
}

// LocalGitHubList is a simplified version of GitHubList without GraphQL types
type LocalGitHubList struct {
	ID          string
	Name        string
	Description string
	Slug        string
	IsPrivate   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ItemCount   int
}

// StarredReposQuery is the GraphQL query for fetching starred repos with node IDs
type StarredReposQuery struct {
	User struct {
		StarredRepositories struct {
			TotalCount githubv4.Int
			PageInfo   struct {
				HasNextPage githubv4.Boolean
				EndCursor   githubv4.String
			}
			Nodes []struct {
				ID         githubv4.ID  // GraphQL node ID
				DatabaseID githubv4.Int // Numeric ID
			}
		} `graphql:"starredRepositories(first: $first, after: $after)"`
	} `graphql:"user(login: $login)"`
}

// RepoNodeIDMapping represents a mapping between database ID and node ID
type RepoNodeIDMapping struct {
	RepoID int64
	NodeID string
}

// Mutations

// CreateUserListMutation creates a new GitHub List
type CreateUserListMutation struct {
	CreateUserList struct {
		List struct {
			ID          githubv4.ID
			Name        githubv4.String
			Description githubv4.String
			Slug        githubv4.String
			IsPrivate   githubv4.Boolean
		}
	} `graphql:"createUserList(input: $input)"`
}

// CreateUserListInput is the input for creating a list
type CreateUserListInput struct {
	Name        githubv4.String  `json:"name"`
	Description githubv4.String  `json:"description"`
	IsPrivate   githubv4.Boolean `json:"isPrivate"`
}

// UpdateUserListMutation updates an existing GitHub List
type UpdateUserListMutation struct {
	UpdateUserList struct {
		List struct {
			ID          githubv4.ID
			Name        githubv4.String
			Description githubv4.String
		}
	} `graphql:"updateUserList(input: $input)"`
}

// UpdateUserListInput is the input for updating a list
type UpdateUserListInput struct {
	ListID      githubv4.ID     `json:"listId"`
	Name        githubv4.String `json:"name"`
	Description githubv4.String `json:"description"`
}

// DeleteUserListMutation deletes a GitHub List
type DeleteUserListMutation struct {
	DeleteUserList struct {
		DeletedListID githubv4.ID
	} `graphql:"deleteUserList(input: $input)"`
}

// DeleteUserListInput is the input for deleting a list
type DeleteUserListInput struct {
	ListID githubv4.ID `json:"listId"`
}

// AddRepoToListMutation adds repositories to a list
type AddRepoToListMutation struct {
	AddStarToUserList struct {
		List struct {
			ID githubv4.ID
		}
	} `graphql:"addStarToUserList(input: $input)"`
}

// AddStarToUserListInput is the input for adding a repo to a list
type AddStarToUserListInput struct {
	ListID       githubv4.ID   `json:"listId"`
	StarredRepoIDs []githubv4.ID `json:"starredRepoIds"`
}

// RemoveRepoFromListMutation removes repositories from a list
type RemoveRepoFromListMutation struct {
	RemoveStarFromUserList struct {
		List struct {
			ID githubv4.ID
		}
	} `graphql:"removeStarFromUserList(input: $input)"`
}

// RemoveStarFromUserListInput is the input for removing a repo from a list
type RemoveStarFromUserListInput struct {
	ListID       githubv4.ID   `json:"listId"`
	StarredRepoIDs []githubv4.ID `json:"starredRepoIds"`
}
