package github

import (
	"fmt"

	"github.com/ethanolivertroy/gogoghstars/internal/storage"
)

// NodeIDMapper helps convert between GitHub node IDs and local repo IDs
type NodeIDMapper struct {
	nodeIDToRepoID map[string]int64   // node ID -> repo ID
	repoIDToNodeID map[int64]string   // repo ID -> node ID
}

// NewNodeIDMapper creates a new NodeIDMapper
func NewNodeIDMapper() *NodeIDMapper {
	return &NodeIDMapper{
		nodeIDToRepoID: make(map[string]int64),
		repoIDToNodeID: make(map[int64]string),
	}
}

// LoadFromMetadata builds the mapping from metadata stored in the database
func (m *NodeIDMapper) LoadFromMetadata(store storage.Storage, repoIDs []int64) error {
	metadataMap, err := store.GetMetadataByRepoIDs(repoIDs)
	if err != nil {
		return fmt.Errorf("failed to load metadata: %w", err)
	}

	for repoID, metadata := range metadataMap {
		if metadata != nil && metadata.GitHubNodeID != "" {
			m.nodeIDToRepoID[metadata.GitHubNodeID] = repoID
			m.repoIDToNodeID[repoID] = metadata.GitHubNodeID
		}
	}

	return nil
}

// AddMapping adds a node ID to repo ID mapping
func (m *NodeIDMapper) AddMapping(nodeID string, repoID int64) {
	m.nodeIDToRepoID[nodeID] = repoID
	m.repoIDToNodeID[repoID] = nodeID
}

// GetRepoID returns the local repo ID for a given node ID
func (m *NodeIDMapper) GetRepoID(nodeID string) (int64, bool) {
	repoID, ok := m.nodeIDToRepoID[nodeID]
	return repoID, ok
}

// GetNodeID returns the GraphQL node ID for a given local repo ID
func (m *NodeIDMapper) GetNodeID(repoID int64) (string, bool) {
	nodeID, ok := m.repoIDToNodeID[repoID]
	return nodeID, ok
}

// ConvertNodeIDsToRepoIDs converts a slice of node IDs to repo IDs
// Returns only the IDs that could be mapped
func (m *NodeIDMapper) ConvertNodeIDsToRepoIDs(nodeIDs []string) []int64 {
	var repoIDs []int64
	for _, nodeID := range nodeIDs {
		if repoID, ok := m.GetRepoID(nodeID); ok {
			repoIDs = append(repoIDs, repoID)
		}
	}
	return repoIDs
}

// ConvertRepoIDsToNodeIDs converts a slice of repo IDs to node IDs
// Returns only the IDs that could be mapped
func (m *NodeIDMapper) ConvertRepoIDsToNodeIDs(repoIDs []int64) []string {
	var nodeIDs []string
	for _, repoID := range repoIDs {
		if nodeID, ok := m.GetNodeID(repoID); ok {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	return nodeIDs
}

// Size returns the number of mappings
func (m *NodeIDMapper) Size() int {
	return len(m.nodeIDToRepoID)
}
