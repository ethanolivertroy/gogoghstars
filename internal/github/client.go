package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// Client wraps the GitHub API client
type Client struct {
	client        *github.Client
	graphqlClient *GraphQLClient
	ctx           context.Context
}

// NewClient creates a new GitHub API client
func NewClient(token string) *Client {
	ctx := context.Background()

	var client *github.Client
	var graphqlClient *GraphQLClient

	if token != "" {
		// Create OAuth2 token source
		ts := oauth2.StaticTokenSource(
			&oauth2.Token{AccessToken: token},
		)
		tc := oauth2.NewClient(ctx, ts)
		client = github.NewClient(tc)

		// Create GraphQL client
		graphqlClient = NewGraphQLClient(token)
	} else {
		// Create unauthenticated client (limited rate)
		client = github.NewClient(nil)
	}

	return &Client{
		client:        client,
		graphqlClient: graphqlClient,
		ctx:           ctx,
	}
}

// GetRateLimit returns the current rate limit status
func (c *Client) GetRateLimit() (*github.RateLimits, error) {
	limits, _, err := c.client.RateLimits(c.ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get rate limits: %w", err)
	}
	return limits, nil
}

// GetAuthenticatedUser returns the authenticated user's login
func (c *Client) GetAuthenticatedUser() (string, error) {
	user, _, err := c.client.Users.Get(c.ctx, "")
	if err != nil {
		return "", fmt.Errorf("failed to get authenticated user: %w", err)
	}
	if user.Login == nil {
		return "", fmt.Errorf("user login is nil")
	}
	return *user.Login, nil
}

// Context returns the client's context
func (c *Client) Context() context.Context {
	return c.ctx
}

// GitHubClient returns the underlying GitHub client
func (c *Client) GitHubClient() *github.Client {
	return c.client
}

// GraphQL returns the GraphQL client
func (c *Client) GraphQL() *GraphQLClient {
	return c.graphqlClient
}
