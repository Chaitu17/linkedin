package memory

import (
	"fmt"
	"linkedin/internal/repository"
	"sync"
)

// connectionRepo uses an adjacency-set for O(1) connection lookups.
type connectionRepo struct {
	mu    sync.RWMutex
	graph map[string]map[string]struct{}
}

func NewConnectionRepository() repository.ConnectionRepository {
	return &connectionRepo{
		graph: make(map[string]map[string]struct{}),
	}
}

func (r *connectionRepo) Connect(userID1, userID2 string) error {
	if userID1 == userID2 {
		return fmt.Errorf("cannot connect user to themselves")
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.graph[userID1] == nil {
		r.graph[userID1] = make(map[string]struct{})
	}
	if r.graph[userID2] == nil {
		r.graph[userID2] = make(map[string]struct{})
	}
	r.graph[userID1][userID2] = struct{}{}
	r.graph[userID2][userID1] = struct{}{}
	return nil
}

func (r *connectionRepo) AreConnected(userID1, userID2 string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if adj, ok := r.graph[userID1]; ok {
		_, connected := adj[userID2]
		return connected
	}
	return false
}

func (r *connectionRepo) GetConnections(userID string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	adj, ok := r.graph[userID]
	if !ok {
		return nil
	}
	result := make([]string, 0, len(adj))
	for id := range adj {
		result = append(result, id)
	}
	return result
}

func (r *connectionRepo) ConnectionCount(userID string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.graph[userID])
}

