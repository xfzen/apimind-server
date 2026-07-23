package advmock

import (
	"context"
	"net/http/httptest"
	"testing"

	"apimind/internal/domain"
	mockruntime "apimind/internal/mock"
	"go.mongodb.org/mongo-driver/bson"
)

type fakeMockStore struct {
	item *domain.AdvancedMock
}

func (s *fakeMockStore) Get(ctx context.Context, interfaceID int64) (*domain.AdvancedMock, error) {
	return s.item, nil
}

func (s *fakeMockStore) Upsert(ctx context.Context, item *domain.AdvancedMock) error {
	s.item = item
	return nil
}

type fakeCaseStore struct {
	list    []domain.AdvancedMockCase
	created []domain.AdvancedMockCase
	updates []bson.M
}

func (s *fakeCaseStore) Create(ctx context.Context, item *domain.AdvancedMockCase) error {
	item.ID = int64(len(s.created) + 1)
	s.created = append(s.created, *item)
	return nil
}

func (s *fakeCaseStore) Get(ctx context.Context, id int64) (*domain.AdvancedMockCase, error) {
	for _, item := range append(s.list, s.created...) {
		if item.ID == id {
			return &item, nil
		}
	}
	return nil, nil
}

func (s *fakeCaseStore) FindOne(ctx context.Context, filter bson.M) (*domain.AdvancedMockCase, error) {
	return nil, nil
}

func (s *fakeCaseStore) ListByInterface(ctx context.Context, interfaceID int64, filter bson.M) ([]domain.AdvancedMockCase, error) {
	out := make([]domain.AdvancedMockCase, 0)
	for _, item := range s.list {
		if item.InterfaceID != interfaceID {
			continue
		}
		if filter != nil {
			if v, ok := filter["ip_enable"]; ok && item.IPEnable != v.(bool) {
				continue
			}
			if v, ok := filter["ip"]; ok && item.IP != v.(string) {
				continue
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *fakeCaseStore) Update(ctx context.Context, id int64, updates bson.M) error {
	s.updates = append(s.updates, updates)
	return nil
}

func (s *fakeCaseStore) Delete(ctx context.Context, id int64) error {
	return nil
}

func TestSaveCaseValidatesAndCreates(t *testing.T) {
	cases := &fakeCaseStore{}
	service := NewService(&fakeMockStore{}, cases, nil)

	_, code, msg, err := service.SaveCase(context.Background(), domain.AdvancedMockCase{
		InterfaceID: 1,
		ProjectID:   2,
		Name:        "ok",
		Code:        201,
		ResBody:     `{"ok":true}`,
		Params:      bson.M{"mode": "ok"},
	})
	if err != nil || code != 0 {
		t.Fatalf("SaveCase failed: code=%d msg=%q err=%v", code, msg, err)
	}
	if len(cases.created) != 1 || !cases.created[0].CaseEnable {
		t.Fatalf("expected created enabled case, got %#v", cases.created)
	}
}

func TestAfterMockPrefersIPAndMostSpecificParams(t *testing.T) {
	cases := &fakeCaseStore{list: []domain.AdvancedMockCase{
		{ID: 1, InterfaceID: 9, IPEnable: false, CaseEnable: true, Params: bson.M{"mode": "ok"}, Code: 202, ResBody: `{"fallback":true}`},
		{ID: 2, InterfaceID: 9, IPEnable: true, IP: "127.0.0.1", CaseEnable: true, Params: bson.M{"mode": "ok", "user": "1"}, Code: 203, Headers: []domain.CaseKeyValue{{Name: "X-Case", Value: "ip"}}, ResBody: `{"ip":true}`},
	}}
	service := NewService(&fakeMockStore{}, cases, nil)

	req := httptest.NewRequest("GET", "/mock/1?mode=ok&user=1", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	mc := &mockruntime.Context{
		InterfaceData: &domain.Interface{ID: 9},
		Request: mockruntime.RequestData{
			Query:       map[string]string{"mode": "ok", "user": "1"},
			HTTPRequest: req,
		},
		MockJSON:  map[string]any{"base": true},
		ResHeader: map[string]any{},
		HTTPCode:  200,
	}
	if err := service.AfterMock(context.Background(), mc); err != nil {
		t.Fatalf("AfterMock: %v", err)
	}
	if mc.HTTPCode != 203 || mc.ResHeader["X-Case"] != "ip" {
		t.Fatalf("expected ip case override, got code=%d headers=%#v body=%#v", mc.HTTPCode, mc.ResHeader, mc.MockJSON)
	}
	body := mc.MockJSON.(map[string]any)
	if body["ip"] != true {
		t.Fatalf("expected ip response body, got %#v", body)
	}
}
