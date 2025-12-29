package models

import (
	"strings"

	"github.com/ethanolivertroy/gogoghstars/internal/github"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
)

// Repo combines GitHub repository data with local metadata
type Repo struct {
	GitHub   *github.StarredRepo
	Metadata *storage.Metadata
}

// NewRepo creates a new Repo instance
func NewRepo(gh *github.StarredRepo, meta *storage.Metadata) *Repo {
	if meta == nil {
		meta = storage.NewMetadata(gh.ID)
	}
	return &Repo{
		GitHub:   gh,
		Metadata: meta,
	}
}

// ID returns the repository ID
func (r *Repo) ID() int64 {
	return r.GitHub.ID
}

// Title returns a display-friendly title
func (r *Repo) Title() string {
	return r.GitHub.FullName
}

// FilterValue implements list.Item interface for filtering
func (r *Repo) FilterValue() string {
	return r.GitHub.FullName
}

// HasTag checks if the repo has a specific tag
func (r *Repo) HasTag(tag string) bool {
	return r.Metadata.HasTag(tag)
}

// IsToReview checks if the repo is marked for review
func (r *Repo) IsToReview() bool {
	return r.Metadata.ReviewStatus == storage.ReviewStatusToReview
}

// IsReviewed checks if the repo has been reviewed
func (r *Repo) IsReviewed() bool {
	return r.Metadata.ReviewStatus == storage.ReviewStatusReviewed
}

// MatchesSearch checks if the repo matches a search query
func (r *Repo) MatchesSearch(query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}

	// Check for special filters
	if strings.HasPrefix(query, "status:") {
		status := strings.TrimPrefix(query, "status:")
		switch status {
		case "to-review", "toreview":
			return r.IsToReview()
		case "reviewed":
			return r.IsReviewed()
		case "none":
			return r.Metadata.ReviewStatus == storage.ReviewStatusNone
		}
	}

	if strings.HasPrefix(query, "tag:") {
		tag := strings.TrimPrefix(query, "tag:")
		return r.HasTag(tag)
	}

	if strings.HasPrefix(query, "lang:") {
		lang := strings.TrimPrefix(query, "lang:")
		return strings.EqualFold(r.GitHub.Language, lang)
	}

	// Regular search across multiple fields
	searchFields := []string{
		strings.ToLower(r.GitHub.Name),
		strings.ToLower(r.GitHub.FullName),
		strings.ToLower(r.GitHub.Description),
		strings.ToLower(r.GitHub.Language),
		strings.ToLower(r.Metadata.Note),
	}

	// Add tags to search fields
	for _, tag := range r.Metadata.Tags {
		searchFields = append(searchFields, strings.ToLower(tag))
	}

	// Add topics to search fields
	for _, topic := range r.GitHub.Topics {
		searchFields = append(searchFields, strings.ToLower(topic))
	}

	// Check if query matches any field
	for _, field := range searchFields {
		if strings.Contains(field, query) {
			return true
		}
	}

	return false
}

// ReviewStatusIcon returns an icon representing the review status
func (r *Repo) ReviewStatusIcon() string {
	switch r.Metadata.ReviewStatus {
	case storage.ReviewStatusToReview:
		return "[!]"
	case storage.ReviewStatusReviewed:
		return "[✓]"
	default:
		return "[ ]"
	}
}

// TagsString returns a comma-separated list of tags
func (r *Repo) TagsString() string {
	if len(r.Metadata.Tags) == 0 {
		return ""
	}
	return strings.Join(r.Metadata.Tags, ", ")
}
