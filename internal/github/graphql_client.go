package github

import (
	"context"

	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

// GraphQLClient wraps the GitHub GraphQL API client
type GraphQLClient struct {
	client *githubv4.Client
	ctx    context.Context
}

// NewGraphQLClient creates a new GitHub GraphQL API client
func NewGraphQLClient(token string) *GraphQLClient {
	ctx := context.Background()

	// Create OAuth2 token source
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	// Create GraphQL client
	client := githubv4.NewClient(tc)

	return &GraphQLClient{
		client: client,
		ctx:    ctx,
	}
}

// Client returns the underlying GraphQL client
func (c *GraphQLClient) Client() *githubv4.Client {
	return c.client
}

// Context returns the client's context
func (c *GraphQLClient) Context() context.Context {
	return c.ctx
}
