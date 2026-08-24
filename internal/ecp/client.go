package ecp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type ClientConfig struct {
	BaseURL              string
	BackchannelBaseURL   string
	AllowedInsecureHosts []string
	LocalMode            bool
	ConnectorID          string
	ConnectorSecret      string
	EnterpriseID         string
	ApplicationID        string
	InstanceID           string
}

type ConnectorClient struct {
	client *connectorv1.Client
	config ClientConfig
}

func NewConnectorClient(config ClientConfig, httpClient *http.Client) (*ConnectorClient, error) {
	if config.BaseURL == "" || config.ConnectorID == "" || config.ConnectorSecret == "" || config.EnterpriseID == "" || config.InstanceID == "" {
		return nil, fmt.Errorf("incomplete ECP connector configuration")
	}
	publicURL, err := url.Parse(strings.TrimRight(config.BaseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse ECP public URL: %w", err)
	}
	if config.BackchannelBaseURL != "" {
		backchannelURL, parseErr := parseBackchannelURL(config.BackchannelBaseURL, config.LocalMode, config.AllowedInsecureHosts)
		if parseErr != nil {
			return nil, parseErr
		}
		httpClient = withOriginRewrite(httpClient, publicURL, backchannelURL)
	}
	client, err := connectorv1.NewClient(config.BaseURL, httpClient)
	if err != nil {
		return nil, err
	}
	client = client.WithCredential(connectorv1.ConnectorCredential{ConnectorID: config.ConnectorID, Secret: config.ConnectorSecret})
	return &ConnectorClient{client: client, config: config}, nil
}

type originRewriteTransport struct {
	publicURL, backchannelURL *url.URL
	next                      http.RoundTripper
}

func (t *originRewriteTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme != t.publicURL.Scheme || !strings.EqualFold(request.URL.Host, t.publicURL.Host) {
		return t.next.RoundTrip(request)
	}
	clone := request.Clone(request.Context())
	clone.URL.Scheme = t.backchannelURL.Scheme
	clone.URL.Host = t.backchannelURL.Host
	clone.URL.Path = strings.TrimRight(t.backchannelURL.Path, "/") + "/" + strings.TrimLeft(request.URL.Path, "/")
	clone.Host = ""
	return t.next.RoundTrip(clone)
}

func withOriginRewrite(client *http.Client, publicURL, backchannelURL *url.URL) *http.Client {
	if client == nil {
		client = http.DefaultClient
	}
	clone := *client
	next := clone.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	clone.Transport = &originRewriteTransport{publicURL: publicURL, backchannelURL: backchannelURL, next: next}
	return &clone
}

func parseBackchannelURL(raw string, localMode bool, allowedInsecureHosts []string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("ECP backchannel URL must be absolute without credentials, query, or fragment")
	}
	allowed := false
	for _, host := range allowedInsecureHosts {
		if strings.EqualFold(strings.TrimSpace(host), parsed.Hostname()) {
			allowed = true
			break
		}
	}
	if parsed.Scheme != "https" && !(localMode && parsed.Scheme == "http" && allowed) {
		return nil, fmt.Errorf("ECP backchannel URL must use HTTPS or an explicitly allowed local HTTP host")
	}
	return parsed, nil
}

func (c *ConnectorClient) Authorize(ctx context.Context, request Request) (Decision, error) {
	value, err := c.client.Authorize(ctx, c.sdkRequest(request))
	if err != nil {
		return Decision{}, err
	}
	return decisionFromSDK(value), nil
}

func (c *ConnectorClient) BatchAuthorize(ctx context.Context, requests []Request) ([]Decision, error) {
	values := make([]connectorv1.AuthorizationRequest, len(requests))
	for index := range requests {
		values[index] = c.sdkRequest(requests[index])
	}
	results, err := c.client.BatchAuthorize(ctx, values)
	if err != nil {
		return nil, err
	}
	decisions := make([]Decision, len(results))
	for index := range results {
		decisions[index] = decisionFromSDK(results[index])
	}
	return decisions, nil
}

func (c *ConnectorClient) AuthenticateServiceCredential(ctx context.Context, credential string, request Request) (string, Decision, error) {
	value, err := c.client.AuthenticateServiceCredential(ctx, connectorv1.ServiceCredentialAuthorizationRequest{
		Credential: credential, ResourceType: request.ResourceType, ResourceID: request.ResourceID,
		Action: request.Action, ResourceVersion: request.ResourceVersion,
	})
	if err != nil {
		return "", Decision{}, err
	}
	return value.PrincipalID, decisionFromSDK(value.Decision), nil
}

func (c *ConnectorClient) ResolveSession(ctx context.Context, token string) (connectorv1.SessionResolution, error) {
	return c.client.ResolveSession(ctx, connectorv1.SessionResolutionRequest{InstanceID: c.config.InstanceID, SessionToken: token})
}

func (c *ConnectorClient) ResolveLegacyIdentity(ctx context.Context, source, subject string) (connectorv1.LegacyIdentityResolution, error) {
	return c.client.ResolveLegacyIdentity(ctx, connectorv1.LegacyIdentityResolutionRequest{LegacySource: source, LegacySubject: subject})
}

func (c *ConnectorClient) BeginProductLogin(ctx context.Context, redirectURI string) (connectorv1.ProductLoginStart, error) {
	return c.client.BeginProductLogin(ctx, connectorv1.ProductLoginStartRequest{
		EnterpriseID: c.config.EnterpriseID, ApplicationInstanceID: c.config.InstanceID, RedirectURI: redirectURI,
	})
}

func (c *ConnectorClient) CompleteProductLogin(ctx context.Context, input connectorv1.ProductLoginCompleteRequest) (connectorv1.ProductLoginComplete, error) {
	return c.client.CompleteProductLogin(ctx, input)
}

func (c *ConnectorClient) ExchangeProductLogin(ctx context.Context, code string) (connectorv1.ProductLoginExchange, error) {
	return c.client.ExchangeProductLogin(ctx, code)
}

func (c *ConnectorClient) RevokeProductSession(ctx context.Context, token string) error {
	return c.client.RevokeProductSession(ctx, connectorv1.SessionRevocationRequest{InstanceID: c.config.InstanceID, SessionToken: token})
}

func (c *ConnectorClient) IngestAuditEvents(ctx context.Context, events []connectorv1.AuditEvent) error {
	return c.client.IngestAuditEvents(ctx, events)
}

func (c *ConnectorClient) PollLifecycleChanges(ctx context.Context, cursor connectorv1.LifecycleCursor) (connectorv1.LifecycleChanges, error) {
	return c.client.PollLifecycleChanges(ctx, cursor)
}

func (c *ConnectorClient) GetDelegationKeySet(ctx context.Context) (connectorv1.SignedKeySet, error) {
	return c.client.GetDelegationKeySet(ctx)
}

func (c *ConnectorClient) AckDelegationKeySet(ctx context.Context, input connectorv1.KeySetAck) error {
	return c.client.AckDelegationKeySet(ctx, input)
}

func (c *ConnectorClient) sdkRequest(request Request) connectorv1.AuthorizationRequest {
	enterpriseID := request.EnterpriseID
	if enterpriseID == "" {
		enterpriseID = c.config.EnterpriseID
	}
	instanceID := request.ApplicationInstanceID
	if instanceID == "" {
		instanceID = c.config.InstanceID
	}
	return connectorv1.AuthorizationRequest{
		EnterpriseID:          enterpriseID,
		ApplicationInstanceID: instanceID,
		PrincipalID:           request.PrincipalID,
		Action:                request.Action,
		ResourceType:          request.ResourceType,
		ResourceID:            request.ResourceID,
		ResourceVersion:       request.ResourceVersion,
	}
}

func decisionFromSDK(value connectorv1.AuthorizationDecision) Decision {
	return Decision{
		Allow:                     value.Allow,
		Reason:                    value.Reason,
		PolicyVersion:             value.PolicyVersion,
		LifecycleVersion:          value.LifecycleVersion,
		IdentitySyncVersion:       value.IdentitySyncVersion,
		AuthorizedResourceVersion: value.AuthorizedResourceVersion,
	}
}
