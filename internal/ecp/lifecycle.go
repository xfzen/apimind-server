package ecp

import (
	"context"
	"sync"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type LifecycleClient interface {
	PollLifecycleChanges(context.Context, connectorv1.LifecycleCursor) (connectorv1.LifecycleChanges, error)
}

type LifecycleCache struct {
	mu      sync.RWMutex
	cursor  string
	states  map[string]string
	version uint64
}

func NewLifecycleCache() *LifecycleCache {
	return &LifecycleCache{states: make(map[string]string)}
}

func (c *LifecycleCache) Sync(ctx context.Context, client LifecycleClient, limit int) error {
	if client == nil {
		return ErrUnavailable
	}
	c.mu.RLock()
	cursor := c.cursor
	c.mu.RUnlock()
	changes, err := client.PollLifecycleChanges(ctx, connectorv1.LifecycleCursor{Cursor: cursor, Limit: limit})
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, change := range changes.Changes {
		c.states[change.PrincipalID] = change.State
		if change.Version > c.version {
			c.version = change.Version
		}
	}
	c.cursor = changes.NextCursor
	return nil
}

func (c *LifecycleCache) Allows(principalID string, minimumVersion uint64) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.version < minimumVersion {
		return false
	}
	state := c.states[principalID]
	return state != "blocked" && state != "disabled" && state != "pending"
}
