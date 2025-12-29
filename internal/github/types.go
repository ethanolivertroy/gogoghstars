package github

import "time"

// StarredRepo represents a GitHub repository that has been starred
type StarredRepo struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	StarsCount  int       `json:"stars_count"`
	Language    string    `json:"language"`
	Topics      []string  `json:"topics"`
	LastUpdated time.Time `json:"last_updated"`
	IsArchived  bool      `json:"is_archived"`
	URL         string    `json:"url"`
	HTMLURL     string    `json:"html_url"`
	StarredAt   time.Time `json:"starred_at"`
}
