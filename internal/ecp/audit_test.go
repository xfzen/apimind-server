package ecp

import (
	"context"
	"testing"
)

type auditOutboxFixture struct{ record AuditRecord }

func (o *auditOutboxFixture) Enqueue(_ context.Context, record AuditRecord) error {
	o.record = record
	return nil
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
