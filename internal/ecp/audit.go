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
	Attempts     int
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

type AuditDeliveryStore interface {
	Pending(context.Context, int, time.Time) ([]AuditRecord, error)
	MarkSent(context.Context, []string, time.Time) error
	MarkRetry(context.Context, string, int, time.Time) error
}

type AuditDispatcher struct {
	store  AuditDeliveryStore
	client AuditClient
	now    func() time.Time
}

func NewAuditDispatcher(store AuditDeliveryStore, client AuditClient) *AuditDispatcher {
	return &AuditDispatcher{store: store, client: client, now: time.Now}
}

func (d *AuditDispatcher) Flush(ctx context.Context) error {
	if d == nil || d.store == nil || d.client == nil {
		return fmt.Errorf("audit dispatcher unavailable")
	}
	for {
		values, err := d.store.Pending(ctx, 100, d.now().UTC())
		if err != nil {
			return err
		}
		if len(values) == 0 {
			return nil
		}
		events := make([]connectorv1.AuditEvent, len(values))
		ids := make([]string, len(values))
		for index, value := range values {
			events[index] = AuditEventFromRecord(value)
			ids[index] = value.OperationID
		}
		if err := d.client.IngestAuditEvents(ctx, events); err != nil {
			for _, value := range values {
				_ = d.store.MarkRetry(ctx, value.OperationID, value.Attempts+1, d.now().UTC().Add(retryDelay(value.Attempts+1)))
			}
			return err
		}
		if err := d.store.MarkSent(ctx, ids, d.now().UTC()); err != nil {
			return err
		}
	}
}

func (d *AuditDispatcher) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		_ = d.Flush(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Duration(1<<uint(attempt-1)) * time.Second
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
