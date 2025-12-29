package storage

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/adrg/xdg"
	"github.com/google/uuid"
	bolt "go.etcd.io/bbolt"
)

const (
	metadataBucket        = "metadata"
	listsBucket           = "lists"
	listMembershipsBucket = "list_memberships"
	cacheBucket           = "cache"
)

// BoltStorage implements the Storage interface using BoltDB
type BoltStorage struct {
	db *bolt.DB
}

// NewBoltStorage creates a new BoltDB storage instance
func NewBoltStorage(dbPath string) (*BoltStorage, error) {
	// If no path specified, use XDG config directory
	if dbPath == "" {
		configPath, err := xdg.ConfigFile("gogoghstars/data.db")
		if err != nil {
			return nil, fmt.Errorf("failed to get config path: %w", err)
		}
		dbPath = configPath
	}

	// Open the database
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{
		Timeout: 1 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create buckets if they don't exist
	err = db.Update(func(tx *bolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists([]byte(metadataBucket)); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(listsBucket)); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(listMembershipsBucket)); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists([]byte(cacheBucket)); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create buckets: %w", err)
	}

	return &BoltStorage{db: db}, nil
}

// Close closes the database connection
func (s *BoltStorage) Close() error {
	return s.db.Close()
}

// GetMetadata retrieves metadata for a repository
func (s *BoltStorage) GetMetadata(repoID int64) (*Metadata, error) {
	var metadata *Metadata

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(metadataBucket))
		if bucket == nil {
			return fmt.Errorf("metadata bucket not found")
		}

		key := []byte(fmt.Sprintf("%d", repoID))
		data := bucket.Get(key)

		if data == nil {
			// Return empty metadata if not found
			metadata = NewMetadata(repoID)
			return nil
		}

		metadata = &Metadata{}
		if err := json.Unmarshal(data, metadata); err != nil {
			return fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		return nil
	})

	return metadata, err
}

// SetMetadata saves metadata for a repository
func (s *BoltStorage) SetMetadata(metadata *Metadata) error {
	metadata.UpdatedAt = time.Now()

	return s.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(metadataBucket))
		if bucket == nil {
			return fmt.Errorf("metadata bucket not found")
		}

		key := []byte(fmt.Sprintf("%d", metadata.RepoID))
		data, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}

		return bucket.Put(key, data)
	})
}

// GetMetadataByRepoIDs retrieves metadata for multiple repositories
func (s *BoltStorage) GetMetadataByRepoIDs(ids []int64) (map[int64]*Metadata, error) {
	result := make(map[int64]*Metadata)

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(metadataBucket))
		if bucket == nil {
			return fmt.Errorf("metadata bucket not found")
		}

		for _, id := range ids {
			key := []byte(fmt.Sprintf("%d", id))
			data := bucket.Get(key)

			if data == nil {
				// Create empty metadata if not found
				result[id] = NewMetadata(id)
				continue
			}

			metadata := &Metadata{}
			if err := json.Unmarshal(data, metadata); err != nil {
				return fmt.Errorf("failed to unmarshal metadata for repo %d: %w", id, err)
			}
			result[id] = metadata
		}

		return nil
	})

	return result, err
}

// GetAllMetadata retrieves all metadata entries
func (s *BoltStorage) GetAllMetadata() ([]*Metadata, error) {
	var result []*Metadata

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(metadataBucket))
		if bucket == nil {
			return fmt.Errorf("metadata bucket not found")
		}

		return bucket.ForEach(func(k, v []byte) error {
			metadata := &Metadata{}
			if err := json.Unmarshal(v, metadata); err != nil {
				return fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
			result = append(result, metadata)
			return nil
		})
	})

	return result, err
}

// AddTag adds a tag to a repository
func (s *BoltStorage) AddTag(repoID int64, tag string) error {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return err
	}

	metadata.AddTag(tag)
	return s.SetMetadata(metadata)
}

// RemoveTag removes a tag from a repository
func (s *BoltStorage) RemoveTag(repoID int64, tag string) error {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return err
	}

	metadata.RemoveTag(tag)
	return s.SetMetadata(metadata)
}

// GetTags retrieves all tags for a repository
func (s *BoltStorage) GetTags(repoID int64) ([]string, error) {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return nil, err
	}
	return metadata.Tags, nil
}

// GetAllTags retrieves all unique tags across all repositories
func (s *BoltStorage) GetAllTags() ([]string, error) {
	tagSet := make(map[string]bool)

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(metadataBucket))
		if bucket == nil {
			return fmt.Errorf("metadata bucket not found")
		}

		return bucket.ForEach(func(k, v []byte) error {
			metadata := &Metadata{}
			if err := json.Unmarshal(v, metadata); err != nil {
				return err
			}

			for _, tag := range metadata.Tags {
				tagSet[tag] = true
			}
			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	// Convert map to slice
	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}

	return tags, nil
}

// SetNote sets a note for a repository
func (s *BoltStorage) SetNote(repoID int64, note string) error {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return err
	}

	metadata.Note = note
	return s.SetMetadata(metadata)
}

// GetNote retrieves a note for a repository
func (s *BoltStorage) GetNote(repoID int64) (string, error) {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return "", err
	}
	return metadata.Note, nil
}

// SetReviewStatus sets the review status for a repository
func (s *BoltStorage) SetReviewStatus(repoID int64, status ReviewStatus) error {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return err
	}

	metadata.ReviewStatus = status
	return s.SetMetadata(metadata)
}

// GetReviewStatus retrieves the review status for a repository
func (s *BoltStorage) GetReviewStatus(repoID int64) (ReviewStatus, error) {
	metadata, err := s.GetMetadata(repoID)
	if err != nil {
		return ReviewStatusNone, err
	}
	return metadata.ReviewStatus, nil
}

// CreateList creates a new list
func (s *BoltStorage) CreateList(name, description, color string) (*RepoList, error) {
	list := &RepoList{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Color:       color,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		// Default values for GitHub sync fields (local-only list)
		IsFromGitHub: false,
		SyncStatus:   SyncStatusLocalOnly,
	}

	err := s.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(listsBucket))
		if bucket == nil {
			return fmt.Errorf("lists bucket not found")
		}

		data, err := json.Marshal(list)
		if err != nil {
			return fmt.Errorf("failed to marshal list: %w", err)
		}

		return bucket.Put([]byte(list.ID), data)
	})

	return list, err
}

// GetLists retrieves all lists
func (s *BoltStorage) GetLists() ([]*RepoList, error) {
	var lists []*RepoList

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(listsBucket))
		if bucket == nil {
			return fmt.Errorf("lists bucket not found")
		}

		return bucket.ForEach(func(k, v []byte) error {
			list := &RepoList{}
			if err := json.Unmarshal(v, list); err != nil {
				return fmt.Errorf("failed to unmarshal list: %w", err)
			}

			// Migration: Set default sync status for legacy lists
			if list.SyncStatus == "" {
				list.SyncStatus = SyncStatusLocalOnly
			}

			lists = append(lists, list)
			return nil
		})
	})

	return lists, err
}

// GetList retrieves a single list by ID
func (s *BoltStorage) GetList(id string) (*RepoList, error) {
	var list *RepoList

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(listsBucket))
		if bucket == nil {
			return fmt.Errorf("lists bucket not found")
		}

		data := bucket.Get([]byte(id))
		if data == nil {
			return fmt.Errorf("list not found: %s", id)
		}

		list = &RepoList{}
		if err := json.Unmarshal(data, list); err != nil {
			return fmt.Errorf("failed to unmarshal list: %w", err)
		}

		// Migration: Set default sync status for legacy lists
		if list.SyncStatus == "" {
			list.SyncStatus = SyncStatusLocalOnly
		}

		return nil
	})

	return list, err
}

// UpdateList updates an existing list
func (s *BoltStorage) UpdateList(list *RepoList) error {
	list.UpdatedAt = time.Now()

	return s.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(listsBucket))
		if bucket == nil {
			return fmt.Errorf("lists bucket not found")
		}

		// Check if list exists
		if bucket.Get([]byte(list.ID)) == nil {
			return fmt.Errorf("list not found: %s", list.ID)
		}

		data, err := json.Marshal(list)
		if err != nil {
			return fmt.Errorf("failed to marshal list: %w", err)
		}

		return bucket.Put([]byte(list.ID), data)
	})
}

// DeleteList deletes a list and all its memberships
func (s *BoltStorage) DeleteList(id string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		// Delete the list
		listsBucket := tx.Bucket([]byte(listsBucket))
		if listsBucket == nil {
			return fmt.Errorf("lists bucket not found")
		}

		if err := listsBucket.Delete([]byte(id)); err != nil {
			return fmt.Errorf("failed to delete list: %w", err)
		}

		// Delete all memberships for this list
		membershipsBucket := tx.Bucket([]byte(listMembershipsBucket))
		if membershipsBucket == nil {
			return fmt.Errorf("memberships bucket not found")
		}

		// Iterate and remove memberships
		c := membershipsBucket.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var listIDs []string
			if err := json.Unmarshal(v, &listIDs); err != nil {
				continue
			}

			// Remove this list ID from the membership
			filtered := make([]string, 0, len(listIDs))
			for _, listID := range listIDs {
				if listID != id {
					filtered = append(filtered, listID)
				}
			}

			// Update or delete the membership
			if len(filtered) == 0 {
				c.Delete()
			} else {
				data, _ := json.Marshal(filtered)
				membershipsBucket.Put(k, data)
			}
		}

		return nil
	})
}

// AddRepoToList adds a repository to a list
func (s *BoltStorage) AddRepoToList(repoID int64, listID string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		// Verify list exists
		listsBucket := tx.Bucket([]byte(listsBucket))
		if listsBucket == nil {
			return fmt.Errorf("lists bucket not found")
		}
		if listsBucket.Get([]byte(listID)) == nil {
			return fmt.Errorf("list not found: %s", listID)
		}

		// Get current memberships for this repo
		membershipsBucket := tx.Bucket([]byte(listMembershipsBucket))
		if membershipsBucket == nil {
			return fmt.Errorf("memberships bucket not found")
		}

		key := []byte(fmt.Sprintf("%d", repoID))
		var listIDs []string

		data := membershipsBucket.Get(key)
		if data != nil {
			if err := json.Unmarshal(data, &listIDs); err != nil {
				return fmt.Errorf("failed to unmarshal memberships: %w", err)
			}
		}

		// Check if already a member
		for _, id := range listIDs {
			if id == listID {
				return nil // Already in the list
			}
		}

		// Add to list
		listIDs = append(listIDs, listID)
		data, err := json.Marshal(listIDs)
		if err != nil {
			return fmt.Errorf("failed to marshal memberships: %w", err)
		}

		return membershipsBucket.Put(key, data)
	})
}

// RemoveRepoFromList removes a repository from a list
func (s *BoltStorage) RemoveRepoFromList(repoID int64, listID string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		membershipsBucket := tx.Bucket([]byte(listMembershipsBucket))
		if membershipsBucket == nil {
			return fmt.Errorf("memberships bucket not found")
		}

		key := []byte(fmt.Sprintf("%d", repoID))
		var listIDs []string

		data := membershipsBucket.Get(key)
		if data == nil {
			return nil // Not in any lists
		}

		if err := json.Unmarshal(data, &listIDs); err != nil {
			return fmt.Errorf("failed to unmarshal memberships: %w", err)
		}

		// Remove the list ID
		filtered := make([]string, 0, len(listIDs))
		for _, id := range listIDs {
			if id != listID {
				filtered = append(filtered, id)
			}
		}

		// Update or delete the membership
		if len(filtered) == 0 {
			return membershipsBucket.Delete(key)
		}

		data, err := json.Marshal(filtered)
		if err != nil {
			return fmt.Errorf("failed to marshal memberships: %w", err)
		}

		return membershipsBucket.Put(key, data)
	})
}

// GetReposForList retrieves all repository IDs in a list
func (s *BoltStorage) GetReposForList(listID string) ([]int64, error) {
	var repoIDs []int64

	err := s.db.View(func(tx *bolt.Tx) error {
		// Verify list exists
		listsBucket := tx.Bucket([]byte(listsBucket))
		if listsBucket == nil {
			return fmt.Errorf("lists bucket not found")
		}
		if listsBucket.Get([]byte(listID)) == nil {
			return fmt.Errorf("list not found: %s", listID)
		}

		// Iterate through memberships to find repos in this list
		membershipsBucket := tx.Bucket([]byte(listMembershipsBucket))
		if membershipsBucket == nil {
			return fmt.Errorf("memberships bucket not found")
		}

		return membershipsBucket.ForEach(func(k, v []byte) error {
			var listIDs []string
			if err := json.Unmarshal(v, &listIDs); err != nil {
				return err
			}

			// Check if this repo is in the target list
			for _, id := range listIDs {
				if id == listID {
					var repoID int64
					fmt.Sscanf(string(k), "%d", &repoID)
					repoIDs = append(repoIDs, repoID)
					break
				}
			}

			return nil
		})
	})

	return repoIDs, err
}

// GetListsForRepo retrieves all list IDs that contain a repository
func (s *BoltStorage) GetListsForRepo(repoID int64) ([]string, error) {
	var listIDs []string

	err := s.db.View(func(tx *bolt.Tx) error {
		membershipsBucket := tx.Bucket([]byte(listMembershipsBucket))
		if membershipsBucket == nil {
			return fmt.Errorf("memberships bucket not found")
		}

		key := []byte(fmt.Sprintf("%d", repoID))
		data := membershipsBucket.Get(key)

		if data == nil {
			return nil // Not in any lists
		}

		if err := json.Unmarshal(data, &listIDs); err != nil {
			return fmt.Errorf("failed to unmarshal memberships: %w", err)
		}

		return nil
	})

	return listIDs, err
}

// GetCachedRepos retrieves cached repository data for a user
func (s *BoltStorage) GetCachedRepos(username string) ([]byte, error) {
	var data []byte

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return fmt.Errorf("cache bucket not found")
		}

		key := []byte(fmt.Sprintf("repos_%s", username))
		data = bucket.Get(key)
		if data == nil {
			return fmt.Errorf("no cached data found")
		}

		// Make a copy since data is only valid during the transaction
		dataCopy := make([]byte, len(data))
		copy(dataCopy, data)
		data = dataCopy

		return nil
	})

	return data, err
}

// SetCachedRepos stores repository data in cache
func (s *BoltStorage) SetCachedRepos(username string, data []byte) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return fmt.Errorf("cache bucket not found")
		}

		key := []byte(fmt.Sprintf("repos_%s", username))
		if err := bucket.Put(key, data); err != nil {
			return fmt.Errorf("failed to cache repos: %w", err)
		}

		// Store timestamp
		timestampKey := []byte(fmt.Sprintf("repos_%s_timestamp", username))
		timestamp := []byte(fmt.Sprintf("%d", time.Now().Unix()))
		if err := bucket.Put(timestampKey, timestamp); err != nil {
			return fmt.Errorf("failed to cache timestamp: %w", err)
		}

		return nil
	})
}

// GetCacheAge returns the Unix timestamp of when the cache was last updated
func (s *BoltStorage) GetCacheAge(username string) (int64, error) {
	var timestamp int64

	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return fmt.Errorf("cache bucket not found")
		}

		timestampKey := []byte(fmt.Sprintf("repos_%s_timestamp", username))
		data := bucket.Get(timestampKey)
		if data == nil {
			return fmt.Errorf("no timestamp found")
		}

		var ts int64
		if _, err := fmt.Sscanf(string(data), "%d", &ts); err != nil {
			return fmt.Errorf("failed to parse timestamp: %w", err)
		}

		timestamp = ts
		return nil
	})

	return timestamp, err
}
