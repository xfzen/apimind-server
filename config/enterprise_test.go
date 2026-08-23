package config

import "testing"

func TestEnterpriseDisabledRequiresNoConfiguration(t *testing.T) {
	if err := (EnterpriseConf{}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestEnterpriseEnabledRejectsRemoteHTTPAndIncompleteIdentity(t *testing.T) {
	value := EnterpriseConf{Enabled: true, BaseURL: "http://ecp.example.com", AdminURL: "https://admin.example.com", AuthRedirectURI: "https://product.example.com/api/enterprise/auth/callback", ProductCookieName: "session"}
	if err := value.Validate(); err == nil {
		t.Fatal("expected insecure ECP URL rejection")
	}
	value.LocalMode = true
	value.BaseURL = "http://127.0.0.1:18890"
	if err := value.Validate(); err == nil {
		t.Fatal("expected incomplete connector identity rejection")
	}
}
