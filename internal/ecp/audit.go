package ecp

import (
	"context"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type AuditRecord struct {
	OperationID  string
	Action       string
	ResourceType string
	ResourceID   string
	Outcome      string
	OccurredAt   time.Time
	SafeDiff     map[string]string
}

type AuditOutbox interface {
	Enqueue(context.Context, AuditRecord) error
}

type AuditClient interface {
	IngestAuditEvents(context.Context, []connectorv1.AuditEvent) error
}

func AuditEventFromRecord(value AuditRecord) connectorv1.AuditEvent {
	return connectorv1.AuditEvent{
		OperationID:  value.OperationID,
		Action:       value.Action,
		ResourceType: value.ResourceType,
		ResourceID:   value.ResourceID,
		Outcome:      value.Outcome,
		OccurredAt:   value.OccurredAt.UTC(),
		SafeDiff:     value.SafeDiff,
	}
}
