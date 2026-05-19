package apimind

import (
	"encoding/json"

	"apimind/api/internal/types"
	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func colLite(col domain.InterfaceCollection) types.ColLite {
	return types.ColLite{
		Id:                  col.ID,
		Name:                col.Name,
		Uid:                 col.UID,
		ProjectId:           col.ProjectID,
		Desc:                col.Desc,
		AddTime:             col.AddTime,
		UpTime:              col.UpTime,
		Index:               col.Index,
		TestReport:          col.TestReport,
		CheckHttpCodeIs200:  col.CheckHTTPCodeIs200,
		CheckResponseSchema: col.CheckResponseSchema,
		CheckResponseField: types.ColCheckResponseField{
			Name:   col.CheckResponseField.Name,
			Value:  col.CheckResponseField.Value,
			Enable: col.CheckResponseField.Enable,
		},
		CheckScript: types.ColCheckScript{
			Content: col.CheckScript.Content,
			Enable:  col.CheckScript.Enable,
		},
		CaseList: []types.CaseLite{},
	}
}

func caseLite(c domain.InterfaceCase) types.CaseLite {
	return types.CaseLite{
		Id:            c.ID,
		Casename:      c.CaseName,
		Uid:           c.UID,
		ColId:         c.CollectionID,
		Index:         c.Index,
		ProjectId:     c.ProjectID,
		InterfaceId:   c.InterfaceID,
		CaseEnv:       c.CaseEnv,
		ReqParams:     caseKeyValues(c.ReqParams),
		ReqQuery:      caseKeyValues(c.ReqQuery),
		ReqHeaders:    caseKeyValues(c.ReqHeaders),
		ReqBodyType:   c.ReqBodyType,
		ReqBodyForm:   caseKeyValues(c.ReqBodyForm),
		ReqBodyOther:  c.ReqBodyOther,
		ResBodyType:   "",
		TestStatus:    c.TestStatus,
		TestResBody:   c.TestResBody,
		TestResHeader: c.TestResHeader,
		MockVerify:    c.MockVerify,
		EnableScript:  c.EnableScript,
		TestScript:    c.TestScript,
		AddTime:       c.AddTime,
		UpTime:        c.UpTime,
	}
}

func caseKeyValues(values []domain.CaseKeyValue) []types.CaseKeyValue {
	out := make([]types.CaseKeyValue, 0, len(values))
	for _, item := range values {
		out = append(out, types.CaseKeyValue{Name: item.Name, Value: item.Value, Enable: item.Enable})
	}
	return out
}

func enrichCaseWithInterface(c domain.InterfaceCase, iface *domain.Interface, project *domain.Project) types.CaseLite {
	item := caseLite(c)
	if iface == nil {
		return item
	}
	item.Method = iface.Method
	item.Title = iface.Title
	item.ReqBodyType = iface.ReqBodyType
	item.ResBodyType = iface.ResBodyType
	item.ResBody = iface.ResBody
	item.ReqBodyIsJsonSchema = iface.ReqBodyIsJSONSchema
	item.ResBodyIsJsonSchema = iface.ResBodyIsJSONSchema
	item.InterfaceUpTime = iface.UpTime
	item.ReqHeaders = mergeInterfaceCaseValues(iface.ReqHeaders, c.ReqHeaders)
	item.ReqBodyForm = mergeInterfaceCaseValues(iface.ReqBodyForm, c.ReqBodyForm)
	item.ReqQuery = mergeInterfaceCaseValues(iface.ReqQuery, c.ReqQuery)
	item.ReqParams = mergeInterfaceSimpleCaseValues(iface.ReqParams, c.ReqParams)
	if project != nil {
		item.Path = project.BasePath + iface.Path
	} else {
		item.Path = iface.Path
	}
	return item
}

func mergeInterfaceCaseValues(defaults []domain.InterfaceKeyValue, current []domain.CaseKeyValue) []types.CaseKeyValue {
	if len(defaults) == 0 {
		return caseKeyValues(current)
	}
	byName := make(map[string]domain.CaseKeyValue, len(current))
	for _, item := range current {
		byName[item.Name] = item
	}
	out := make([]types.CaseKeyValue, 0, len(defaults))
	for _, item := range defaults {
		enable := true
		if item.Enable != nil {
			enable = *item.Enable
		}
		value := item.Value
		if existing, ok := byName[item.Name]; ok {
			value = existing.Value
			enable = existing.Enable
		}
		out = append(out, types.CaseKeyValue{
			Name:     item.Name,
			Value:    value,
			Enable:   enable,
			Example:  item.Example,
			Desc:     item.Desc,
			Required: item.Required,
			Typ:      item.Type,
		})
	}
	return out
}

func mergeInterfaceSimpleCaseValues(defaults []domain.InterfaceSimpleParam, current []domain.CaseKeyValue) []types.CaseKeyValue {
	if len(defaults) == 0 {
		return caseKeyValues(current)
	}
	byName := make(map[string]domain.CaseKeyValue, len(current))
	for _, item := range current {
		byName[item.Name] = item
	}
	out := make([]types.CaseKeyValue, 0, len(defaults))
	for _, item := range defaults {
		value := ""
		enable := true
		if existing, ok := byName[item.Name]; ok {
			value = existing.Value
			enable = existing.Enable
		}
		out = append(out, types.CaseKeyValue{
			Name:    item.Name,
			Value:   value,
			Enable:  enable,
			Example: item.Example,
			Desc:    item.Desc,
		})
	}
	return out
}

func parseCaseKeyValues(raw string) ([]domain.CaseKeyValue, error) {
	if raw == "" {
		return nil, nil
	}
	var values []domain.CaseKeyValue
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil, err
	}
	return values, nil
}

func parseHeader(raw string) (bson.M, error) {
	if raw == "" {
		return nil, nil
	}
	var value bson.M
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, err
	}
	return value, nil
}

func parseReorderData(raw string) ([]struct {
	ID    int64 `json:"id"`
	Index int64 `json:"index"`
}, error) {
	var items []struct {
		ID    int64 `json:"id"`
		Index int64 `json:"index"`
	}
	if raw == "" {
		return items, nil
	}
	err := json.Unmarshal([]byte(raw), &items)
	return items, err
}
