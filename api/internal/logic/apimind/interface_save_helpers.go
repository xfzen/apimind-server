package apimind

import (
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
