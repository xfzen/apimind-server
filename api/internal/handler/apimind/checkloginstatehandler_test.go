package apimind

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/api/internal/svc"
	"apimind/config"
	"apimind/internal/domain"
	ecpintegration "apimind/internal/ecp"
	usersvc "apimind/internal/service/user"
	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type statusSessionClient func(context.Context, string) (connectorv1.SessionResolution, error)

func (f statusSessionClient) ResolveSession(ctx context.Context, token string) (connectorv1.SessionResolution, error) {
	return f(ctx, token)
}

type statusProductUserResolver func(context.Context, ecpintegration.ProductIdentity) (int64, error)

func (f statusProductUserResolver) ResolveProductUser(ctx context.Context, identity ecpintegration.ProductIdentity) (int64, error) {
	return f(ctx, identity)
}

type statusUsers struct{ user *domain.User }

func (s statusUsers) FindByID(context.Context, int64) (*domain.User, error)     { return s.user, nil }
func (s statusUsers) FindByEmail(context.Context, string) (*domain.User, error) { return nil, nil }
func (s statusUsers) CountByEmail(context.Context, string) (int64, error)       { return 0, nil }
func (s statusUsers) Create(context.Context, *domain.User) error                { return nil }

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

func TestCheckLoginStateUsesEnterpriseProductIdentityWithoutLegacyCookies(t *testing.T) {
	principals := ecpintegration.NewPrincipalResolver(true, "enterprise_session", statusSessionClient(func(context.Context, string) (connectorv1.SessionResolution, error) {
		return connectorv1.SessionResolution{PrincipalID: "pri-1", Email: "member@example.com", ExpiresAt: time.Now().Add(time.Hour)}, nil
	}))
	principals.SetProductIdentityBridge(statusProductUserResolver(func(context.Context, ecpintegration.ProductIdentity) (int64, error) { return 42, nil }))
	users := statusUsers{user: &domain.User{ID: 42, Username: "member", Email: "member@example.com", Type: "enterprise"}}
	ctx := &svc.ServiceContext{
		Config:      config.Config{Enterprise: config.EnterpriseConf{Enabled: true, ProductCookieName: "enterprise_session"}},
		UserService: &usersvc.Service{Users: users}, ECPPrincipals: principals,
	}
	request := httptest.NewRequest(http.MethodGet, "/api/user/status", nil)
	request.AddCookie(&http.Cookie{Name: "enterprise_session", Value: "product-token"})
	response := httptest.NewRecorder()
	CheckLoginStateHandler(ctx).ServeHTTP(response, request)
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	data, _ := body["data"].(map[string]any)
	if response.Code != http.StatusOK || body["errcode"] != float64(0) || data["_id"] != float64(42) {
		t.Fatalf("status=%d body=%v", response.Code, body)
	}
}
