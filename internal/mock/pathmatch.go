package mock

import "strings"

func matchPath(apiPath, apiRule string) (map[string]string, int, bool) {
	apiPaths := strings.Split(apiPath, "/")
	apiRules := strings.Split(apiRule, "/")
	if len(apiPaths) != len(apiRules) {
		return nil, 0, false
	}
	params := map[string]string{}
	weight := 0
	for i := range apiRules {
		rule := strings.TrimSpace(apiRules[i])
		part := apiPaths[i]
		if rule == "" {
			continue
		}
		if strings.HasPrefix(rule, "{") && strings.HasSuffix(rule, "}") && len(rule) > 2 {
			params[rule[1:len(rule)-1]] = part
			continue
		}
		if strings.HasPrefix(rule, ":") && len(rule) > 1 {
			params[rule[1:]] = part
			continue
		}
		if strings.Contains(rule, "{") && strings.Contains(rule, "}") {
			values, ok := matchEmbeddedParams(part, rule)
			if !ok {
				return nil, 0, false
			}
			for k, v := range values {
				params[k] = v
			}
			continue
		}
		if rule != part {
			return nil, 0, false
		}
		weight++
	}
	return params, weight, true
}

func matchEmbeddedParams(part, rule string) (map[string]string, bool) {
	params := map[string]string{}
	for {
		start := strings.IndexByte(rule, '{')
		if start < 0 {
			return params, rule == part
		}
		end := strings.IndexByte(rule[start:], '}')
		if end < 0 {
			return nil, false
		}
		end += start
		prefix := rule[:start]
		if !strings.HasPrefix(part, prefix) {
			return nil, false
		}
		part = strings.TrimPrefix(part, prefix)
		name := rule[start+1 : end]
		rule = rule[end+1:]
		nextLiteral := rule
		if nextStart := strings.IndexByte(rule, '{'); nextStart >= 0 {
			nextLiteral = rule[:nextStart]
		}
		if nextLiteral == "" {
			params[name] = part
			part = ""
			continue
		}
		nextIndex := strings.Index(part, nextLiteral)
		if nextIndex < 0 {
			return nil, false
		}
		params[name] = part[:nextIndex]
		part = part[nextIndex:]
	}
}
