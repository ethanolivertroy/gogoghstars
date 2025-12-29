package main

import (
	"fmt"
	"os"

	"github.com/ethanolivertroy/gogoghstars/internal/github"
	"github.com/ethanolivertroy/gogoghstars/internal/storage"
	"github.com/ethanolivertroy/gogoghstars/internal/sync"
)

func main() {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		fmt.Println("Error: GITHUB_TOKEN environment variable not set")
		os.Exit(1)
	}

	// Create GitHub client
	ghClient := github.NewClient(token)

	// Get authenticated user
	username, err := ghClient.GetAuthenticatedUser()
	if err != nil {
		fmt.Printf("Error getting authenticated user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Authenticated as: %s\n\n", username)

	// Open BoltDB storage
	dbPath := fmt.Sprintf("%s/.gogoghstars/stars.db", os.Getenv("HOME"))
	store, err := storage.NewBoltStorage(dbPath)
	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	fmt.Println("Starting GitHub Lists sync...")

	// Run sync
	result, err := sync.SyncGitHubLists(ghClient, store, username)
	if err != nil {
		fmt.Printf("Sync failed: %v\n", err)
		os.Exit(1)
	}

	// Print results
	fmt.Println("\n=== Sync Results ===")
	fmt.Printf("Lists fetched from GitHub: %d\n", result.ListsFetched)
	fmt.Printf("New lists created: %d\n", result.ListsCreated)
	fmt.Printf("Lists updated: %d\n", result.ListsUpdated)
	fmt.Printf("Lists unchanged: %d\n", result.ListsUnchanged)
	fmt.Printf("Memberships synced: %d\n", result.MembershipsSync)

	if result.HasWarnings() {
		fmt.Printf("\nWarnings: %d\n", len(result.Warnings))
		for _, warning := range result.Warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}

	if result.HasErrors() {
		fmt.Printf("\nErrors: %d\n", len(result.Errors))
		for _, err := range result.Errors {
			fmt.Printf("  - %v\n", err)
		}
	}

	// List all lists in database
	fmt.Println("\n=== All Lists in Database ===")
	lists, err := store.GetLists()
	if err != nil {
		fmt.Printf("Error loading lists: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Total lists: %d\n\n", len(lists))
	for i, list := range lists {
		syncIcon := "📍" // Local only
		if list.IsFromGitHub {
			syncIcon = "🔗" // Synced with GitHub
		}

		repos, _ := store.GetReposForList(list.ID)
		fmt.Printf("%d. %s %s (%d repos)\n", i+1, syncIcon, list.Name, len(repos))
		if list.Description != "" {
			fmt.Printf("   Description: %s\n", list.Description)
		}
		if list.IsFromGitHub {
			fmt.Printf("   GitHub ID: %s\n", list.GitHubID)
			fmt.Printf("   Sync Status: %s\n", list.SyncStatus)
		}
		fmt.Println()
	}
}
