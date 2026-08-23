package ecp

import (
	"context"
	"testing"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type auditOutboxFixture struct{ record AuditRecord }

func (o *auditOutboxFixture) Enqueue(_ context.Context, record AuditRecord) error {
	o.record = record
	return nil
}

type deliveryFixture struct {
	values []AuditRecord
	sent   []string
}

func (f *deliveryFixture) Pending(context.Context, int, time.Time) ([]AuditRecord, error) {
	values := f.values
	f.values = nil
	return values, nil
}
func (f *deliveryFixture) MarkSent(_ context.Context, values []string, _ time.Time) error {
	f.sent = append(f.sent, values...)
	return nil
}
func (*deliveryFixture) MarkRetry(context.Context, string, int, time.Time) error { return nil }

type auditClientFixture struct{ events []connectorv1.AuditEvent }

func (f *auditClientFixture) IngestAuditEvents(_ context.Context, events []connectorv1.AuditEvent) error {
	f.events = append(f.events, events...)
	return nil
}

func TestAuditDispatcherFlushesDurableOutboxBeforeOffboarding(t *testing.T) {
	store := &deliveryFixture{values: []AuditRecord{{OperationID: "op-1", Action: "legacy_auth.use", ResourceType: "principal", ResourceID: "pri-1", Outcome: "allowed"}}}
	client := &auditClientFixture{}
	if err := NewAuditDispatcher(store, client).Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.events) != 1 || client.events[0].OperationID != "op-1" || len(store.sent) != 1 || store.sent[0] != "op-1" {
		t.Fatalf("events=%+v sent=%v", client.events, store.sent)
	}
}

func TestLegacyUsageObserverEnqueuesCountableAuditRecord(t *testing.T) {
	outbox := &auditOutboxFixture{}
	observer := NewLegacyUsageObserver(outbox)
	if err := observer.ObserveLegacySession(context.Background(), Principal{ID: "principal-1", Legacy: true}, AuthorizationSurface{ID: "http:GET:/api/project/get"}); err != nil {
		t.Fatal(err)
	}
	if outbox.record.OperationID == "" || outbox.record.Action != "legacy_auth.use" || outbox.record.ResourceID != "principal-1" || outbox.record.Outcome != "allowed" {
		t.Fatalf("record=%+v", outbox.record)
	}
}
