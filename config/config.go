package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/rest"
)

type MongoConf struct {
	URI      string `json:",default=mongodb://127.0.0.1:27017"`
	Database string `json:",default=yapi"`
}

type YapiConf struct {
	RegisterEnabled    bool   `json:",default=true"`
	LDAPEnabled        bool   `json:",default=false"`
	ScriptEnable       bool   `json:",default=false"`
	SequenceStep       int64  `json:",default=1"`
	DefaultUserEnabled bool   `json:",default=false"`
	DefaultUsername    string `json:",optional"`
	DefaultPassword    string `json:",optional"`
}

type MCPConf struct {
	Enabled        bool     `json:",default=false"`
	AuthEnabled    bool     `json:",default=false"`
	Path           string   `json:",default=/mcp"`
	AllowedOrigins []string `json:",optional"`
}

type EnterpriseConf struct {
	Enabled                       bool     `json:",default=false"`
	BaseURL                       string   `json:",optional"`
	BackchannelBaseURL            string   `json:",optional"`
	AllowedInsecureHosts          []string `json:",optional"`
	AdminURL                      string   `json:",optional"`
	EnterpriseID                  string   `json:",optional"`
	ApplicationID                 string   `json:",optional"`
	InstanceID                    string   `json:",optional"`
	ConnectorID                   string   `json:",optional"`
	ConnectorSecretEnv            string   `json:",optional"`
	ConnectorSecretFile           string   `json:",optional"`
	ProductCookieName             string   `json:",default=_apimind_enterprise_session"`
	AuthRedirectURI               string   `json:",optional"`
	LocalMode                     bool     `json:",default=false"`
	CallbackClientID              string   `json:",optional"`
	CallbackSecretEnv             string   `json:",optional"`
	CallbackSecretFile            string   `json:",optional"`
	DelegationIssuer              string   `json:",default=ecp"`
	DelegationRootPublicKeyEnv    string   `json:",optional"`
	DelegationRootPublicKeyFile   string   `json:",optional"`
	DelegationRootFingerprint     string   `json:",optional"`
	DelegationRootFingerprintFile string   `json:",optional"`
	LegacyAuthCompat              bool     `json:",default=false"`
	LegacyAuthDeadline            string   `json:",optional"`
	LegacyAuthCutoff              bool     `json:",default=false"`
}

func (c EnterpriseConf) Validate() error {
	if !c.Enabled {
		if c.LegacyAuthCompat || c.LegacyAuthDeadline != "" || c.LegacyAuthCutoff {
			return fmt.Errorf("Enterprise legacy auth settings require Enterprise.Enabled")
		}
		return nil
	}
	if c.LegacyAuthCutoff && c.LegacyAuthCompat {
		return fmt.Errorf("Enterprise legacy auth compatibility cannot be enabled after irreversible cutoff")
	}
	if c.LegacyAuthCompat {
		deadline, err := time.Parse(time.RFC3339, c.LegacyAuthDeadline)
		if err != nil {
			return fmt.Errorf("Enterprise.LegacyAuthDeadline must be RFC3339 while compatibility is enabled")
		}
		now := time.Now().UTC()
		if !now.Before(deadline.UTC()) {
			return fmt.Errorf("Enterprise.LegacyAuthDeadline must be in the future")
		}
		if deadline.UTC().Sub(now) > 30*24*time.Hour {
			return fmt.Errorf("Enterprise legacy auth compatibility cannot exceed 30 days")
		}
	}
	for name, value := range map[string]string{"BaseURL": c.BaseURL, "AdminURL": c.AdminURL, "AuthRedirectURI": c.AuthRedirectURI} {
		parsed, err := url.Parse(value)
		if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return fmt.Errorf("Enterprise.%s must be an absolute URL without credentials, query, or fragment", name)
		}
		if parsed.Scheme != "https" && !(c.LocalMode && parsed.Scheme == "http" && (parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "localhost")) {
			return fmt.Errorf("Enterprise.%s must use HTTPS or local loopback HTTP", name)
		}
	}
	if c.BackchannelBaseURL != "" {
		parsed, err := url.Parse(c.BackchannelBaseURL)
		if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return fmt.Errorf("Enterprise.BackchannelBaseURL must be an absolute URL without credentials, query, or fragment")
		}
		if parsed.Scheme != "https" && !(c.LocalMode && parsed.Scheme == "http" && containsHost(c.AllowedInsecureHosts, parsed.Hostname())) {
			return fmt.Errorf("Enterprise.BackchannelBaseURL must use HTTPS or an explicitly allowed local HTTP host")
		}
	}
	if c.EnterpriseID == "" || c.ApplicationID == "" || c.InstanceID == "" || c.ConnectorID == "" || (c.ConnectorSecretEnv == "" && c.ConnectorSecretFile == "") || c.CallbackClientID == "" || (c.CallbackSecretEnv == "" && c.CallbackSecretFile == "") || c.DelegationIssuer == "" || (c.DelegationRootPublicKeyEnv == "" && c.DelegationRootPublicKeyFile == "") || (c.DelegationRootFingerprint == "" && c.DelegationRootFingerprintFile == "") {
		return fmt.Errorf("Enterprise connector identity is incomplete")
	}
	for name, value := range map[string]string{"ConnectorSecretEnv": c.ConnectorSecretEnv, "CallbackSecretEnv": c.CallbackSecretEnv, "DelegationRootPublicKeyEnv": c.DelegationRootPublicKeyEnv} {
		if value == "" {
			continue
		}
		if matched, _ := regexp.MatchString(`^[A-Z_][A-Z0-9_]*$`, value); !matched {
			return fmt.Errorf("Enterprise.%s must be an environment variable name", name)
		}
	}
	for name, value := range map[string]string{"ConnectorSecretFile": c.ConnectorSecretFile, "CallbackSecretFile": c.CallbackSecretFile, "DelegationRootPublicKeyFile": c.DelegationRootPublicKeyFile, "DelegationRootFingerprintFile": c.DelegationRootFingerprintFile} {
		if value != "" && !strings.HasPrefix(value, "/") {
			return fmt.Errorf("Enterprise.%s must be an absolute path", name)
		}
	}
	if (c.ConnectorSecretEnv != "" && c.ConnectorSecretFile != "") || (c.CallbackSecretEnv != "" && c.CallbackSecretFile != "") || (c.DelegationRootPublicKeyEnv != "" && c.DelegationRootPublicKeyFile != "") || (c.DelegationRootFingerprint != "" && c.DelegationRootFingerprintFile != "") {
		return fmt.Errorf("Enterprise secret sources must not be ambiguous")
	}
	connectorSecretSource := c.ConnectorSecretEnv + "\x00" + c.ConnectorSecretFile
	callbackSecretSource := c.CallbackSecretEnv + "\x00" + c.CallbackSecretFile
	if c.CallbackClientID == c.ConnectorID || connectorSecretSource == callbackSecretSource {
		return fmt.Errorf("Enterprise callback and Connector trust channels must use separate credentials")
	}
	if matched, _ := regexp.MatchString(`^[A-Za-z0-9_]+$`, c.ProductCookieName); !matched {
		return fmt.Errorf("Enterprise.ProductCookieName is invalid")
	}
	return nil
}

func containsHost(values []string, wanted string) bool {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if matched, _ := regexp.MatchString(`^[A-Za-z0-9.-]+$`, value); matched && strings.EqualFold(value, wanted) {
			return true
		}
	}
	return false
}

type Config struct {
	rest.RestConf
	Mongo      MongoConf
	Yapi       YapiConf
	MCP        MCPConf
	Enterprise EnterpriseConf `json:",optional"`
}
