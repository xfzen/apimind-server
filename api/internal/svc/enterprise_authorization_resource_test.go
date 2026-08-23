package svc

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"apimind/config"
	ecpintegration "apimind/internal/ecp"
)

func TestAuthorizationRequestValuesPreserveJSONBody(t *testing.T) {
	body := []byte(`{"project_id":20,"items":[{"interface_id":7}]}`)
	request := httptest.NewRequest(http.MethodPost, "/api/interface/up", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	values, err := authorizationRequestValues(request)
	if err != nil {
		t.Fatal(err)
	}
	if firstInt(values, "project_id") != 20 || firstInt(values, "interface_id") != 7 {
		t.Fatalf("values=%+v", values)
	}
	restored, err := io.ReadAll(request.Body)
	if err != nil || !bytes.Equal(restored, body) {
		t.Fatalf("restored=%q err=%v", restored, err)
	}
}

func TestResolveApplicationInstanceDoesNotReadProductData(t *testing.T) {
	serviceContext := &ServiceContext{Config: config.Config{Enterprise: config.EnterpriseConf{InstanceID: "instance-1"}}}
	resource, err := serviceContext.ResolveHTTPResource(context.Background(), ecpintegration.AuthorizationMapping{ResourceResolver: "application_instance"}, httptest.NewRequest(http.MethodGet, "/api/project/list", nil))
	if err != nil || resource.Type != "instance" || resource.ID != "instance-1" {
		t.Fatalf("resource=%+v err=%v", resource, err)
	}
}

func TestMockPathProjectID(t *testing.T) {
	if got := mockPathProjectID("/mock/42/users/1"); got != 42 {
		t.Fatalf("project id=%d", got)
	}
	if got := mockPathProjectID("/api/mock/42"); got != 0 {
		t.Fatalf("unexpected project id=%d", got)
	}
}
