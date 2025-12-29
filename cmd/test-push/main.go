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

	fmt.Println("Creating a test local list...")

	// Create a local-only list
	testList, err := store.CreateList("Test Local List", "This list was created locally and should be pushed to GitHub", "#FF6FFF")
	if err != nil {
		fmt.Printf("Error creating test list: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created local list: %s (ID: %s)\n\n", testList.Name, testList.ID)

	// Add a few repos to the list (if we have any)
	allMeta, _ := store.GetAllMetadata()
	repoCount := 0
	for _, meta := range allMeta {
		if repoCount >= 3 {
			break
		}
		err = store.AddRepoToList(meta.RepoID, testList.ID)
		if err == nil {
			repoCount++
		}
	}
	fmt.Printf("Added %d repos to the test list\n\n", repoCount)

	fmt.Println("Running sync (should push local list to GitHub)...")

	// Run sync
	result, err := sync.SyncGitHubLists(ghClient, store, username)
	if err != nil {
		fmt.Printf("Sync failed: %v\n", err)
		os.Exit(1)
	}

	// Print results
	fmt.Println("\n=== Sync Results ===")
	fmt.Printf("Lists fetched from GitHub: %d\n", result.ListsFetched)
	fmt.Printf("Lists pushed to GitHub: %d\n", result.ListsPushed)
	fmt.Printf("Push failures: %d\n", result.ListsPushFailed)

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

	// Verify the list now has a GitHub ID
	updatedList, err := store.GetList(testList.ID)
	if err != nil {
		fmt.Printf("\nError fetching updated list: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n=== Updated Test List ===")
	fmt.Printf("Name: %s\n", updatedList.Name)
	fmt.Printf("GitHub ID: %s\n", updatedList.GitHubID)
	fmt.Printf("Is From GitHub: %v\n", updatedList.IsFromGitHub)
	fmt.Printf("Sync Status: %s\n", updatedList.SyncStatus)

	if updatedList.GitHubID != "" {
		fmt.Println("\n✓ SUCCESS: Local list was pushed to GitHub!")
		fmt.Println("Check your GitHub Stars page to verify the list appears there.")
	} else {
		fmt.Println("\n✗ FAILED: List was not pushed to GitHub")
	}
}
