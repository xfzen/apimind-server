package apimind

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestParseAddProjectMemberReqAcceptsNumericAndStringUIDs(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/project/add_member", strings.NewReader(`{
		"id": 18,
		"member_uids": [11, "12"],
		"role": "dev"
	}`))
	req.Header.Set("Content-Type", "application/json")

	got, err := parseAddProjectMemberReq(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Id != 18 || got.Role != "dev" {
		t.Fatalf("unexpected request fields: %#v", got)
	}
	if want := []string{"11", "12"}; !reflect.DeepEqual(got.MemberUids, want) {
		t.Fatalf("member_uids=%#v want %#v", got.MemberUids, want)
	}
}

func TestParseAddGroupMemberReqAcceptsNumericAndStringUIDs(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/group/add_member", strings.NewReader(`{
		"id": 11,
		"groupId": 11,
		"member_uids": [11, "12"],
		"role": "dev"
	}`))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	got, err := parseAddGroupMemberReq(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Id != 11 || got.GroupId != 11 || got.Role != "dev" {
		t.Fatalf("unexpected request fields: %#v", got)
	}
	if want := []string{"11", "12"}; !reflect.DeepEqual(got.MemberUids, want) {
		t.Fatalf("member_uids=%#v want %#v", got.MemberUids, want)
	}
}
