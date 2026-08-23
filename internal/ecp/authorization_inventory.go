package ecp

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed authorization_inventory.yaml
var authorizationInventorySource []byte

type AuthorizationSurface struct {
	ID       string
	Kind     string
	Method   string
	Path     string
	Name     string
	ReadOnly bool
}

type AuthorizationMapping struct {
	ActorSource      string
	Action           string
	ResourceType     string
	ResourceResolver string
	AccessClass      string
	AuditClass       string
	Owner            string
	PublicReason     string
}

type authorizationRule struct {
	Kind             string `json:"kind"`
	Method           string `json:"method"`
	Path             string `json:"path"`
	PathPrefix       string `json:"path_prefix"`
	Name             string `json:"name"`
	NamePrefix       string `json:"name_prefix"`
	ActorSource      string `json:"actor_source"`
	ReadAction       string `json:"read_action"`
	WriteAction      string `json:"write_action"`
	ResourceType     string `json:"resource_type"`
	ResourceResolver string `json:"resource_resolver"`
	AccessClass      string `json:"access_class"`
	AuditClass       string `json:"audit_class"`
	Owner            string `json:"owner"`
	PublicReason     string `json:"public_reason"`
}

type Inventory struct {
	Version int                 `json:"version"`
	Rules   []authorizationRule `json:"rules"`
}

func AuthorizationInventory() Inventory {
	var value Inventory
	if err := json.Unmarshal(authorizationInventorySource, &value); err != nil || value.Version != 1 {
		panic("invalid enterprise authorization inventory")
	}
	return value
}

func (i Inventory) Resolve(surface AuthorizationSurface) (AuthorizationMapping, bool) {
	for _, rule := range i.Rules {
		if !ruleMatches(rule, surface) {
			continue
		}
		action := rule.WriteAction
		if surface.ReadOnly || isReadMethod(surface.Method) {
			action = rule.ReadAction
		}
		return AuthorizationMapping{
			ActorSource: rule.ActorSource, Action: action, ResourceType: rule.ResourceType,
			ResourceResolver: rule.ResourceResolver, AccessClass: rule.AccessClass,
			AuditClass: rule.AuditClass, Owner: rule.Owner, PublicReason: rule.PublicReason,
		}, true
	}
	return AuthorizationMapping{}, false
}

func ruleMatches(rule authorizationRule, surface AuthorizationSurface) bool {
	if rule.Kind != surface.Kind || (rule.Method != "" && !strings.EqualFold(rule.Method, surface.Method)) {
		return false
	}
	if rule.Path != "" && rule.Path != surface.Path {
		return false
	}
	if rule.PathPrefix != "" && !strings.HasPrefix(surface.Path, rule.PathPrefix) {
		return false
	}
	if rule.Name != "" && rule.Name != surface.Name {
		return false
	}
	return rule.NamePrefix == "" || strings.HasPrefix(surface.Name, rule.NamePrefix)
}

func isReadMethod(method string) bool {
	switch strings.ToUpper(method) {
	case "GET", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}
