package storage

// Storage defines the interface for persisting repository metadata
type Storage interface {
	// Tag operations
	AddTag(repoID int64, tag string) error
	RemoveTag(repoID int64, tag string) error
	GetTags(repoID int64) ([]string, error)
	GetAllTags() ([]string, error)

	// Note operations
	SetNote(repoID int64, note string) error
	GetNote(repoID int64) (string, error)

	// Review status operations
	SetReviewStatus(repoID int64, status ReviewStatus) error
	GetReviewStatus(repoID int64) (ReviewStatus, error)

	// Metadata operations
	GetMetadata(repoID int64) (*Metadata, error)
	SetMetadata(metadata *Metadata) error
	GetMetadataByRepoIDs(ids []int64) (map[int64]*Metadata, error)
	GetAllMetadata() ([]*Metadata, error)

	// List operations
	CreateList(name, description, color string) (*RepoList, error)
	GetLists() ([]*RepoList, error)
	GetList(id string) (*RepoList, error)
	UpdateList(list *RepoList) error
	DeleteList(id string) error

	// List membership operations (many-to-many: repos <-> lists)
	AddRepoToList(repoID int64, listID string) error
	RemoveRepoFromList(repoID int64, listID string) error
	GetReposForList(listID string) ([]int64, error)
	GetListsForRepo(repoID int64) ([]string, error)

	// Cache operations
	GetCachedRepos(username string) ([]byte, error)
	SetCachedRepos(username string, data []byte) error
	GetCacheAge(username string) (int64, error) // Returns Unix timestamp

	// Cleanup
	Close() error
}
