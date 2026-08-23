package ecp

import (
	"context"
	"errors"
)

var ErrProjectionConflict = errors.New("projection operation conflicts with prior payload")

type CompatibilityProjection struct {
	OperationID  string
	ResourceType string
	ResourceID   string
	PayloadHash  string
	Payload      []byte
}

type ProjectionStore interface {
	Apply(context.Context, CompatibilityProjection) (bool, error)
}

type ProjectionService struct{ store ProjectionStore }

func NewProjectionService(store ProjectionStore) *ProjectionService {
	return &ProjectionService{store: store}
}

func (s *ProjectionService) Apply(ctx context.Context, value CompatibilityProjection) (bool, error) {
	if s == nil || s.store == nil || value.OperationID == "" || value.ResourceType == "" || value.ResourceID == "" || value.PayloadHash == "" {
		return false, errors.New("invalid compatibility projection")
	}
	return s.store.Apply(ctx, value)
}
