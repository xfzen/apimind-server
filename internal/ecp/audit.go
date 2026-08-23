package ecp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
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

type LegacyUsageObserver struct{ outbox AuditOutbox }

func NewLegacyUsageObserver(outbox AuditOutbox) *LegacyUsageObserver {
	return &LegacyUsageObserver{outbox: outbox}
}

func (o *LegacyUsageObserver) ObserveLegacySession(ctx context.Context, principal Principal, surface AuthorizationSurface) error {
	if o == nil || o.outbox == nil || principal.ID == "" || surface.ID == "" {
		return fmt.Errorf("legacy audit outbox unavailable")
	}
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return err
	}
	return o.outbox.Enqueue(ctx, AuditRecord{OperationID: "legacy-" + hex.EncodeToString(value), Action: "legacy_auth.use", ResourceType: "principal", ResourceID: principal.ID, Outcome: "allowed", OccurredAt: time.Now().UTC(), SafeDiff: map[string]string{"surface": surface.ID}})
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
