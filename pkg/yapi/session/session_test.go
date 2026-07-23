package session

import (
	"testing"
	"time"
)

func TestIssueAndVerifyToken(t *testing.T) {
	token, err := IssueToken(11, "passsalt", time.Hour)
	if err != nil {
		t.Fatalf("IssueToken() error = %v", err)
	}

	uid, err := VerifyToken(token, "passsalt")
	if err != nil {
		t.Fatalf("VerifyToken() error = %v", err)
	}
	if uid != 11 {
		t.Fatalf("VerifyToken() uid=%d want 11", uid)
	}
}

func TestVerifyTokenRejectsWrongPasssalt(t *testing.T) {
	token, err := IssueToken(11, "passsalt", time.Hour)
	if err != nil {
		t.Fatalf("IssueToken() error = %v", err)
	}

	if _, err := VerifyToken(token, "other-passsalt"); err == nil {
		t.Fatal("expected wrong passsalt to fail")
	}
}

func TestCodecUsesConfiguredTTL(t *testing.T) {
	codec := NewCodec(7 * 24 * time.Hour)
	token, err := codec.Issue(12, "passsalt")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	uid, err := codec.Verify(token, "passsalt")
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if uid != 12 {
		t.Fatalf("Verify() uid=%d want 12", uid)
	}
}

func TestCookieNames(t *testing.T) {
	if TokenCookieName != "_yapi_token" || UIDCookieName != "_yapi_uid" {
		t.Fatalf("unexpected cookie names: %s %s", TokenCookieName, UIDCookieName)
	}
}
