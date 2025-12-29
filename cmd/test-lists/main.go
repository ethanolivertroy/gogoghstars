package main

import (
	"fmt"
	"os"

	"github.com/ethanolivertroy/gogoghstars/internal/github"
)

func main() {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		fmt.Println("Error: GITHUB_TOKEN environment variable not set")
		os.Exit(1)
	}

	// Create GitHub client
	client := github.NewClient(token)

	// Get authenticated user
	username, err := client.GetAuthenticatedUser()
	if err != nil {
		fmt.Printf("Error getting authenticated user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Authenticated as: %s\n\n", username)

	// Fetch GitHub Lists via GraphQL
	fmt.Println("Fetching GitHub Lists...")
	lists, err := client.GraphQL().FetchUserLists(username)
	if err != nil {
		fmt.Printf("Error fetching lists: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d GitHub Lists:\n\n", len(lists))

	for i, list := range lists {
		fmt.Printf("%d. %s\n", i+1, list.Name)
		if list.Description != "" {
			fmt.Printf("   Description: %s\n", list.Description)
		}
		fmt.Printf("   Items: %d\n", list.ItemCount)
		fmt.Printf("   Private: %v\n", list.IsPrivate)
		fmt.Printf("   GitHub ID: %s\n", list.ID)
		fmt.Println()
	}
}
