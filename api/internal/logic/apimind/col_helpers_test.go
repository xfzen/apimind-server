package apimind

import (
	"testing"

	"apimind/internal/domain"
)

func TestColLiteIncludesYApiCollectionSettings(t *testing.T) {
	col := colLite(domain.InterfaceCollection{
		ID:                 3,
		TestReport:         `{"ok":true}`,
		CheckHTTPCodeIs200: true,
		CheckResponseField: domain.InterfaceCheckResponseField{Name: "code", Value: "0", Enable: true},
		CheckScript:        domain.InterfaceCheckScript{Content: "assert.ok(true)", Enable: true},
	})

	if col.TestReport != `{"ok":true}` || !col.CheckHttpCodeIs200 {
		t.Fatalf("collection settings not copied: %+v", col)
	}
	if col.CheckResponseField.Name != "code" || col.CheckResponseField.Value != "0" || !col.CheckResponseField.Enable {
		t.Fatalf("response field rule not copied: %+v", col.CheckResponseField)
	}
	if col.CheckScript.Content != "assert.ok(true)" || !col.CheckScript.Enable {
		t.Fatalf("script rule not copied: %+v", col.CheckScript)
	}
}

func TestEnrichCaseWithInterfaceMatchesYApiCaseListShape(t *testing.T) {
	enable := true
	item := enrichCaseWithInterface(
		domain.InterfaceCase{
			ID:          9,
			ProjectID:   17,
			InterfaceID: 8,
			ReqHeaders:  []domain.CaseKeyValue{{Name: "Authorization", Value: "token", Enable: false}},
		},
		&domain.Interface{
			ID:         8,
			Title:      "detail",
			Path:       "/users/:id",
			Method:     "GET",
			ProjectID:  17,
			ReqHeaders: []domain.InterfaceKeyValue{{Name: "Authorization", Value: "", Enable: &enable, Desc: "auth"}},
			ReqParams:  []domain.InterfaceSimpleParam{{Name: "id", Example: "1"}},
			ResBody:    `{"ok":true}`,
			UpTime:     123,
		},
		&domain.Project{BasePath: "/api"},
	)

	if item.Path != "/api/users/:id" || item.Title != "detail" || item.Method != "GET" {
		t.Fatalf("interface fields not merged: %+v", item)
	}
	if len(item.ReqHeaders) != 1 || item.ReqHeaders[0].Value != "token" || item.ReqHeaders[0].Enable {
		t.Fatalf("case header value not overlaid onto interface header: %+v", item.ReqHeaders)
	}
	if len(item.ReqParams) != 1 || item.ReqParams[0].Name != "id" || item.ReqParams[0].Example != "1" {
		t.Fatalf("path params not copied: %+v", item.ReqParams)
	}
	if item.ResBody != `{"ok":true}` || item.InterfaceUpTime != 123 {
		t.Fatalf("response metadata not copied: %+v", item)
	}
}
