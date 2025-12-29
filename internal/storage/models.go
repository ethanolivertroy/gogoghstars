package storage

import "time"

// ReviewStatus represents the review state of a repository
type ReviewStatus int

const (
	// ReviewStatusNone indicates the repo hasn't been reviewed yet
	ReviewStatusNone ReviewStatus = iota
	// ReviewStatusToReview indicates the repo needs to be reviewed
	ReviewStatusToReview
	// ReviewStatusReviewed indicates the repo has been reviewed
	ReviewStatusReviewed
)

// String returns the string representation of ReviewStatus
func (rs ReviewStatus) String() string {
	switch rs {
	case ReviewStatusToReview:
		return "to-review"
	case ReviewStatusReviewed:
		return "reviewed"
	default:
		return "none"
	}
}

// Metadata contains user-specific data for a repository
type Metadata struct {
	RepoID       int64        `json:"repo_id"`
	GitHubNodeID string       `json:"github_node_id,omitempty"` // GraphQL node ID (e.g., "R_kgDOA89u_s")
	Tags         []string     `json:"tags"`
	Note         string       `json:"note"`
	ReviewStatus ReviewStatus `json:"review_status"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// NewMetadata creates a new Metadata instance with default values
func NewMetadata(repoID int64) *Metadata {
	return &Metadata{
		RepoID:       repoID,
		Tags:         []string{},
		Note:         "",
		ReviewStatus: ReviewStatusNone,
		UpdatedAt:    time.Now(),
	}
}

// AddTag adds a tag to the metadata if it doesn't already exist
func (m *Metadata) AddTag(tag string) bool {
	for _, t := range m.Tags {
		if t == tag {
			return false // Tag already exists
		}
	}
	m.Tags = append(m.Tags, tag)
	m.UpdatedAt = time.Now()
	return true
}

// RemoveTag removes a tag from the metadata
func (m *Metadata) RemoveTag(tag string) bool {
	for i, t := range m.Tags {
		if t == tag {
			m.Tags = append(m.Tags[:i], m.Tags[i+1:]...)
			m.UpdatedAt = time.Now()
			return true
		}
	}
	return false
}

// HasTag checks if the metadata has a specific tag
func (m *Metadata) HasTag(tag string) bool {
	for _, t := range m.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// SyncStatus constants for RepoList
const (
	SyncStatusSynced     = "synced"      // Synced with GitHub
	SyncStatusLocalOnly  = "local-only"  // Local list not on GitHub
	SyncStatusGitHubOnly = "github-only" // GitHub list not yet saved locally
)

// RepoList represents a custom list of repositories
type RepoList struct {
	ID          string    `json:"id"`           // UUID (local ID)
	Name        string    `json:"name"`         // Display name (e.g., "Work Projects", "To Learn")
	Description string    `json:"description"`  // Optional description
	Color       string    `json:"color"`        // Hex color for tab styling
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// GitHub sync fields
	GitHubID     string    `json:"github_id,omitempty"`      // GitHub node ID (e.g., "UL_kwDOA89u_s4ATNVT")
	IsFromGitHub bool      `json:"is_from_github"`           // True if synced from GitHub
	LastSyncedAt time.Time `json:"last_synced_at,omitempty"` // Last sync timestamp
	GitHubSlug   string    `json:"github_slug,omitempty"`    // GitHub list slug
	IsPrivate    bool      `json:"is_private"`               // GitHub privacy setting
	SyncStatus   string    `json:"sync_status"`              // "synced", "local-only", "github-only"
}

// ListColors provides a predefined palette for list styling
var ListColors = []string{
	"#5A56E0", // Purple
	"#EE6FF8", // Pink
	"#02BA84", // Green
	"#00B7EB", // Blue
	"#FF9500", // Amber
	"#FF6FFF", // Bright Pink
	"#00D9FF", // Cyan
	"#FFB800", // Gold
	"#7D79F6", // Light Purple
	"#04D99D", // Vibrant Green
}

// GetColorForIndex returns a color from the palette based on index
func GetColorForIndex(index int) string {
	if index < 0 || index >= len(ListColors) {
		if len(ListColors) > 0 {
			index = index % len(ListColors)
		} else {
			return "#5A56E0" // Default purple
		}
	}
	return ListColors[index]
}

// DefaultListColor returns the default color for new lists
func DefaultListColor() string {
	if len(ListColors) > 0 {
		return ListColors[0]
	}
	return "#5A56E0" // Default purple
}
