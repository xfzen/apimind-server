package apimind

import (
	"encoding/json"
	"strings"
	"time"

	"apimind/api/internal/types"
	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func domainInterfaceKeyValues(values []types.InterfaceSaveKeyValue) []domain.InterfaceKeyValue {
	out := make([]domain.InterfaceKeyValue, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value.Name) == "" {
			continue
		}
		out = append(out, domain.InterfaceKeyValue{
			Name:     value.Name,
			Value:    value.Value,
			Example:  value.Example,
			Desc:     value.Desc,
			Required: value.Required,
			Type:     value.Typ,
		})
	}
	return out
}

func domainInterfaceParams(values []types.InterfaceSaveParam) []domain.InterfaceSimpleParam {
	out := make([]domain.InterfaceSimpleParam, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value.Name) == "" {
			continue
		}
		out = append(out, domain.InterfaceSimpleParam{
			Name:    value.Name,
			Desc:    value.Desc,
			Example: value.Example,
		})
	}
	return out
}

func interfaceSaveFields(req *types.InterfaceImportReq) bson.M {
	path := strings.TrimSpace(req.Path)
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}
	status := req.Status
	if status == "" {
		status = "undone"
	}
	reqBodyType := req.ReqBodyType
	if reqBodyType == "" {
		reqBodyType = "json"
	}
	resBodyType := req.ResBodyType
	if resBodyType == "" {
		resBodyType = "json"
	}
	return bson.M{
		"title":                   strings.TrimSpace(req.Title),
		"path":                    path,
		"method":                  method,
		"catid":                   req.Catid,
		"desc":                    req.Desc,
		"markdown":                req.Markdown,
		"status":                  status,
		"type":                    "static",
		"query_path":              domain.InterfaceQueryPath{Path: path, Params: []domain.InterfaceQueryParam{}},
		"req_params":              domainInterfaceParams(req.ReqParams),
		"req_query":               domainInterfaceKeyValues(req.ReqQuery),
		"req_headers":             domainInterfaceKeyValues(req.ReqHeaders),
		"req_body_type":           reqBodyType,
		"req_body_form":           domainInterfaceKeyValues(req.ReqBodyForm),
		"req_body_other":          req.ReqBodyOther,
		"req_body_is_json_schema": req.ReqBodyIsJsonSchema,
		"res_body_type":           resBodyType,
		"res_body":                req.ResBody,
		"res_body_is_json_schema": req.ResBodyIsJsonSchema,
		"api_opened":              req.ApiOpened,
		"tag":                     req.Tag,
	}
}

func interfaceUpdateFields(req *types.InterfaceUpdateReq) bson.M {
	keys := rawFieldSet(req.Raw)
	fields := bson.M{}
	if hasRaw(keys, "title") {
		fields["title"] = strings.TrimSpace(req.Title)
	}
	if hasRaw(keys, "path") {
		fields["path"] = strings.TrimSpace(req.Path)
	}
	if hasRaw(keys, "method") {
		fields["method"] = strings.ToUpper(strings.TrimSpace(req.Method))
	}
	if hasRaw(keys, "catid") {
		fields["catid"] = parseFlexibleInt64(req.Catid)
	}
	if hasRaw(keys, "desc") {
		fields["desc"] = req.Desc
	}
	if hasRaw(keys, "markdown") {
		fields["markdown"] = req.Markdown
	}
	if hasRaw(keys, "status") {
		fields["status"] = req.Status
	}
	if hasRaw(keys, "req_query") {
		fields["req_query"] = domainInterfaceKeyValues(req.ReqQuery)
	}
	if hasRaw(keys, "req_headers") {
		fields["req_headers"] = domainInterfaceKeyValues(req.ReqHeaders)
	}
	if hasRaw(keys, "req_params") {
		fields["req_params"] = domainInterfaceParams(req.ReqParams)
	}
	if hasRaw(keys, "req_body_type") {
		fields["req_body_type"] = strings.ToLower(strings.TrimSpace(req.ReqBodyType))
	}
	if hasRaw(keys, "req_body_form") {
		fields["req_body_form"] = domainInterfaceKeyValues(req.ReqBodyForm)
	}
	if hasRaw(keys, "req_body_other") {
		fields["req_body_other"] = req.ReqBodyOther
	} else if hasRaw(keys, "reqBody") {
		fields["req_body_other"] = req.ReqBody
	}
	if hasRaw(keys, "req_body_is_json_schema") {
		fields["req_body_is_json_schema"] = req.ReqBodyIsJsonSchema
	}
	if hasRaw(keys, "res_body_type") {
		fields["res_body_type"] = strings.ToLower(strings.TrimSpace(req.ResBodyType))
	}
	if hasRaw(keys, "res_body") {
		fields["res_body"] = req.ResBodyLegacy
	} else if hasRaw(keys, "resBody") {
		fields["res_body"] = req.ResBody
	}
	if hasRaw(keys, "res_body_is_json_schema") {
		fields["res_body_is_json_schema"] = req.ResBodyIsJsonSchema
	}
	if hasRaw(keys, "api_opened") {
		fields["api_opened"] = req.ApiOpened
	}
	if hasRaw(keys, "custom_field_value") {
		fields["custom_field_value"] = req.CustomFieldValue
	}
	if hasRaw(keys, "tag") {
		fields["tag"] = req.Tag
	}
	return fields
}

func interfaceFromSaveReq(req *types.InterfaceImportReq) domain.Interface {
	fields := interfaceSaveFields(req)
	now := time.Now().Unix()
	return domain.Interface{
		Title:               fields["title"].(string),
		Path:                fields["path"].(string),
		Method:              fields["method"].(string),
		ProjectID:           req.ProjectId,
		CatID:               req.Catid,
		Desc:                req.Desc,
		Markdown:            req.Markdown,
		AddTime:             now,
		UpTime:              now,
		Status:              fields["status"].(string),
		Type:                "static",
		QueryPath:           fields["query_path"].(domain.InterfaceQueryPath),
		ReqParams:           fields["req_params"].([]domain.InterfaceSimpleParam),
		ReqQuery:            fields["req_query"].([]domain.InterfaceKeyValue),
		ReqHeaders:          fields["req_headers"].([]domain.InterfaceKeyValue),
		ReqBodyType:         fields["req_body_type"].(string),
		ReqBodyIsJSONSchema: req.ReqBodyIsJsonSchema,
		ReqBodyForm:         fields["req_body_form"].([]domain.InterfaceKeyValue),
		ReqBodyOther:        req.ReqBodyOther,
		ResBodyType:         fields["res_body_type"].(string),
		ResBody:             req.ResBody,
		ResBodyIsJSONSchema: req.ResBodyIsJsonSchema,
		APIOpened:           req.ApiOpened,
		Tag:                 req.Tag,
	}
}

func rawFieldSet(raw string) map[string]bool {
	fields := map[string]bool{}
	if strings.TrimSpace(raw) == "" {
		return fields
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return fields
	}
	for key := range obj {
		fields[key] = true
	}
	return fields
}

func hasRaw(fields map[string]bool, key string) bool {
	return fields[key]
}
