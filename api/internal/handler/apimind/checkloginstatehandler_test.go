package apimind

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"apimind/api/internal/svc"
	"apimind/config"
	"apimind/internal/domain"
	usersvc "apimind/internal/service/user"
)

func TestCheckLoginStateUnauthenticatedYapiEnvelope(t *testing.T) {
	ctx := &svc.ServiceContext{
		Config: config.Config{
			Yapi: config.YapiConf{RegisterEnabled: true, LDAPEnabled: false},
		},
		UserService: &usersvc.Service{RegisterEnabled: true, LDAPEnabled: false},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/user/status", nil)
	rec := httptest.NewRecorder()
	CheckLoginStateHandler(ctx).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["errcode"] != float64(usersvc.ErrCodeUnauth) {
		t.Fatalf("errcode=%v body=%v", body["errcode"], body)
	}
	if _, ok := body["code"]; ok {
		t.Fatalf("unexpected code field: %v", body)
	}
	if _, ok := body["msg"]; ok {
		t.Fatalf("unexpected msg field: %v", body)
	}
	if body["ladp"] != false || body["canRegister"] != true {
		t.Fatalf("unexpected flags: %v", body)
	}
	if body["data"] != nil {
		t.Fatalf("data=%v want nil", body["data"])
	}
}

func TestUserInfoIncludesYApiStatusID(t *testing.T) {
	info, ok := userInfo(&domain.User{ID: 12, Username: "admin", Email: "admin@example.com", Role: "admin", Type: "site"}).(interface {
	})
	if !ok {
		t.Fatalf("unexpected userInfo type")
	}
	raw, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if body["_id"] != float64(12) || body["id"] != float64(12) || body["uid"] != float64(12) {
		t.Fatalf("status user ids not compatible: %v", body)
	}
}
