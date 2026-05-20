package wiki

import (
	"context"
	"testing"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type fakeStore struct {
	nextID int64
	byProj map[int64]*domain.Wiki
}

func newFakeStore() *fakeStore {
	return &fakeStore{nextID: 1, byProj: map[int64]*domain.Wiki{}}
}

func (s *fakeStore) Get(_ context.Context, projectID int64) (*domain.Wiki, error) {
	return s.byProj[projectID], nil
}

func (s *fakeStore) Create(_ context.Context, wiki *domain.Wiki) error {
	wiki.ID = s.nextID
	s.nextID++
	cp := *wiki
	s.byProj[wiki.ProjectID] = &cp
	return nil
}

func (s *fakeStore) Update(_ context.Context, id int64, updates bson.M) error {
	for _, wiki := range s.byProj {
		if wiki.ID != id {
			continue
		}
		if value, ok := updates["desc"].(string); ok {
			wiki.Desc = value
		}
		if value, ok := updates["markdown"].(string); ok {
			wiki.Markdown = value
		}
		if value, ok := updates["username"].(string); ok {
			wiki.Username = value
		}
		if value, ok := updates["uid"].(int64); ok {
			wiki.UID = value
		}
		return nil
	}
	return nil
}

func (s *fakeStore) UpdateEditUID(_ context.Context, id, uid int64) error {
	for _, wiki := range s.byProj {
		if wiki.ID == id {
			wiki.EditUID = uid
		}
	}
	return nil
}

type fakeLogs struct {
	items []domain.Log
}

func (l *fakeLogs) Create(_ context.Context, log *domain.Log) error {
	l.items = append(l.items, *log)
	return nil
}

func TestUpCreatesWikiAndWritesLog(t *testing.T) {
	store := newFakeStore()
	logs := &fakeLogs{}
	svc := NewService(store, logs)

	data, code, _, err := svc.Up(context.Background(), UpInput{
		ProjectID: 7,
		Desc:      "公共说明",
		Markdown:  "## wiki",
		UID:       12,
		Username:  "alice",
	})
	if err != nil || code != 0 {
		t.Fatalf("Up() code=%d err=%v", code, err)
	}
	created, ok := data.(*domain.Wiki)
	if !ok || created.ID == 0 {
		t.Fatalf("expected created wiki, got %#v", data)
	}
	got, _ := store.Get(context.Background(), 7)
	if got == nil || got.Desc != "公共说明" || got.Markdown != "## wiki" {
		t.Fatalf("wiki not saved correctly: %#v", got)
	}
	if len(logs.items) != 1 || logs.items[0].Data["type"] != "wiki" {
		t.Fatalf("wiki log not written: %#v", logs.items)
	}
}

func TestUpUpdatesExistingWikiAndKeepsOldDescInLog(t *testing.T) {
	store := newFakeStore()
	logs := &fakeLogs{}
	svc := NewService(store, logs)
	_, _, _, _ = svc.Up(context.Background(), UpInput{ProjectID: 7, Desc: "old", UID: 12, Username: "alice"})

	data, code, _, err := svc.Up(context.Background(), UpInput{ProjectID: 7, Desc: "new", Markdown: "md", UID: 13, Username: "bob"})
	if err != nil || code != 0 {
		t.Fatalf("Up() code=%d err=%v", code, err)
	}
	if got, ok := data.(map[string]any); !ok || got["ok"] != 1 {
		t.Fatalf("expected update result, got %#v", data)
	}
	got, _ := store.Get(context.Background(), 7)
	if got.Desc != "new" || got.Markdown != "md" || got.Username != "bob" {
		t.Fatalf("wiki not updated: %#v", got)
	}
	if len(logs.items) != 2 || logs.items[1].Data["old"] != "old" || logs.items[1].Data["current"] != "new" {
		t.Fatalf("update log not compatible: %#v", logs.items)
	}
}
