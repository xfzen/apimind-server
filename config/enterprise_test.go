package config

import (
	"testing"
	"time"
)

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

func TestEnterpriseEnabledRequiresSeparateCallbackCredential(t *testing.T) {
	value := EnterpriseConf{
		Enabled: true, LocalMode: true, BaseURL: "http://127.0.0.1:18890", AdminURL: "http://127.0.0.1:4001",
		AuthRedirectURI: "http://127.0.0.1:4000/api/enterprise/auth/callback", ProductCookieName: "session",
		EnterpriseID: "enterprise-1", ApplicationID: "apimind", InstanceID: "instance-1",
		ConnectorID: "product-to-ecp", ConnectorSecretEnv: "PRODUCT_TO_ECP_SECRET",
		CallbackClientID: "product-to-ecp", CallbackSecretEnv: "PRODUCT_TO_ECP_SECRET",
		DelegationIssuer: "ecp", DelegationRootPublicKeyEnv: "ECP_DELEGATION_ROOT_PUBLIC_KEY", DelegationRootFingerprint: "root-fingerprint",
	}
	if err := value.Validate(); err == nil {
		t.Fatal("expected trust-channel credential reuse rejection")
	}
	value.CallbackClientID = "ecp-to-product"
	value.CallbackSecretEnv = "ECP_TO_PRODUCT_SECRET"
	if err := value.Validate(); err != nil {
		t.Fatalf("separate callback credential rejected: %v", err)
	}
}

func TestEnterpriseLocalBackchannelRequiresExplicitInsecureHost(t *testing.T) {
	value := validEnterpriseConf()
	value.BackchannelBaseURL = "http://host.docker.internal:18890"
	if err := value.Validate(); err == nil {
		t.Fatal("expected non-loopback HTTP backchannel rejection without allowlist")
	}
	value.AllowedInsecureHosts = []string{"host.docker.internal"}
	if err := value.Validate(); err != nil {
		t.Fatalf("allowlisted local backchannel rejected: %v", err)
	}
	value.LocalMode = false
	if err := value.Validate(); err == nil {
		t.Fatal("expected HTTP backchannel rejection outside local mode")
	}
}

func TestLegacyAuthCompatibilityRequiresBoundedFutureDeadline(t *testing.T) {
	value := validEnterpriseConf()
	value.LegacyAuthCompat = true
	if err := value.Validate(); err == nil {
		t.Fatal("expected missing legacy auth deadline rejection")
	}
	value.LegacyAuthDeadline = time.Now().UTC().Add(31 * 24 * time.Hour).Format(time.RFC3339)
	if err := value.Validate(); err == nil {
		t.Fatal("expected excessive legacy auth window rejection")
	}
	value.LegacyAuthDeadline = time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	if err := value.Validate(); err != nil {
		t.Fatalf("bounded compatibility rejected: %v", err)
	}
	value.LegacyAuthCutoff = true
	if err := value.Validate(); err == nil {
		t.Fatal("expected compatibility after irreversible cutoff rejection")
	}
}

func validEnterpriseConf() EnterpriseConf {
	return EnterpriseConf{
		Enabled: true, LocalMode: true, BaseURL: "http://127.0.0.1:18890", AdminURL: "http://127.0.0.1:4001",
		AuthRedirectURI: "http://127.0.0.1:4000/api/enterprise/auth/callback", ProductCookieName: "session",
		EnterpriseID: "enterprise-1", ApplicationID: "apimind", InstanceID: "instance-1",
		ConnectorID: "product-to-ecp", ConnectorSecretEnv: "PRODUCT_TO_ECP_SECRET",
		CallbackClientID: "ecp-to-product", CallbackSecretEnv: "ECP_TO_PRODUCT_SECRET",
		DelegationIssuer: "ecp", DelegationRootPublicKeyEnv: "ECP_DELEGATION_ROOT_PUBLIC_KEY", DelegationRootFingerprint: "root-fingerprint",
	}
}
