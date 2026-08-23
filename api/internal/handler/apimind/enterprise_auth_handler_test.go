package apimind

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/api/internal/svc"
	"apimind/config"
	ecpintegration "apimind/internal/ecp"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type enterpriseLoginClientFixture struct{ revoked string }

func (*enterpriseLoginClientFixture) BeginProductLogin(context.Context, string) (connectorv1.ProductLoginStart, error) {
	return connectorv1.ProductLoginStart{TransactionID: "transaction", State: "state", PKCEVerifier: "verifier", Nonce: "nonce", AuthorizationURL: "https://id.example.com/auth", ExpiresAt: time.Now().Add(time.Minute)}, nil
}
func (*enterpriseLoginClientFixture) CompleteProductLogin(context.Context, connectorv1.ProductLoginCompleteRequest) (connectorv1.ProductLoginComplete, error) {
	return connectorv1.ProductLoginComplete{ExchangeCode: "exchange", ExpiresAt: time.Now().Add(time.Minute)}, nil
}
func (*enterpriseLoginClientFixture) ExchangeProductLogin(context.Context, string) (connectorv1.ProductLoginExchange, error) {
	return connectorv1.ProductLoginExchange{SessionToken: "product-session", CSRFToken: "csrf", ExpiresAt: time.Now().Add(time.Hour)}, nil
}
func (c *enterpriseLoginClientFixture) RevokeProductSession(_ context.Context, token string) error {
	c.revoked = token
	return nil
}

type enterpriseLoginStoreFixture struct {
	values map[string]ecpintegration.LoginTransaction
}

func (s *enterpriseLoginStoreFixture) Create(_ context.Context, value ecpintegration.LoginTransaction) error {
	if s.values == nil {
		s.values = make(map[string]ecpintegration.LoginTransaction)
	}
	s.values[value.Handle] = value
	return nil
}
func (s *enterpriseLoginStoreFixture) Consume(_ context.Context, handle string, _ time.Time) (ecpintegration.LoginTransaction, bool, error) {
	value, found := s.values[handle]
	delete(s.values, handle)
	return value, found, nil
}

func TestEnterpriseAuthHandlersKeepOIDCAndProductCookiesSameOrigin(t *testing.T) {
	client, store := &enterpriseLoginClientFixture{}, &enterpriseLoginStoreFixture{}
	serviceContext := &svc.ServiceContext{
		Config:   config.Config{Enterprise: config.EnterpriseConf{Enabled: true, LocalMode: true, AuthRedirectURI: "http://127.0.0.1:4000/api/enterprise/auth/callback", ProductCookieName: "enterprise_session"}},
		ECPLogin: ecpintegration.NewLoginFlow(client, store),
	}

	startResponse := httptest.NewRecorder()
	EnterpriseAuthStartHandler(serviceContext).ServeHTTP(startResponse, httptest.NewRequest(http.MethodGet, "/api/enterprise/auth/start", nil))
	if startResponse.Code != http.StatusFound || startResponse.Header().Get("Location") != "https://id.example.com/auth" {
		t.Fatalf("start status=%d location=%q", startResponse.Code, startResponse.Header().Get("Location"))
	}
	var transactionCookie *http.Cookie
	for _, cookie := range startResponse.Result().Cookies() {
		if cookie.Name == enterpriseLoginCookie {
			transactionCookie = cookie
		}
	}
	if transactionCookie == nil || !transactionCookie.HttpOnly || transactionCookie.Secure || transactionCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("transaction cookie = %+v", transactionCookie)
	}

	callbackRequest := httptest.NewRequest(http.MethodGet, "/api/enterprise/auth/callback?state=state&code=code", nil)
	callbackRequest.AddCookie(transactionCookie)
	callbackResponse := httptest.NewRecorder()
	EnterpriseAuthCallbackHandler(serviceContext).ServeHTTP(callbackResponse, callbackRequest)
	if callbackResponse.Code != http.StatusFound || callbackResponse.Header().Get("Location") != "/" {
		t.Fatalf("callback status=%d location=%q body=%s", callbackResponse.Code, callbackResponse.Header().Get("Location"), callbackResponse.Body.String())
	}
	var productCookie *http.Cookie
	for _, cookie := range callbackResponse.Result().Cookies() {
		if cookie.Name == "enterprise_session" && cookie.Value != "" {
			productCookie = cookie
		}
	}
	if productCookie == nil || !productCookie.HttpOnly || productCookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("product cookie = %+v", productCookie)
	}

	logoutRequest := httptest.NewRequest(http.MethodPost, "/api/enterprise/auth/logout", nil)
	logoutRequest.AddCookie(productCookie)
	logoutResponse := httptest.NewRecorder()
	EnterpriseLogoutHandler(serviceContext).ServeHTTP(logoutResponse, logoutRequest)
	if logoutResponse.Code != http.StatusOK || client.revoked != "product-session" {
		t.Fatalf("logout status=%d revoked=%q", logoutResponse.Code, client.revoked)
	}
}

func TestEnterpriseAuthStartIsAbsentInCommunityMode(t *testing.T) {
	response := httptest.NewRecorder()
	EnterpriseAuthStartHandler(&svc.ServiceContext{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/enterprise/auth/start", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d", response.Code)
	}
}
