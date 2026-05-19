package apimind

import (
	"encoding/json"

	"apimind/api/internal/types"
	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func colLite(col domain.InterfaceCollection) types.ColLite {
	return types.ColLite{
		Id:        col.ID,
		Name:      col.Name,
		Uid:       col.UID,
		ProjectId: col.ProjectID,
		Desc:      col.Desc,
		AddTime:   col.AddTime,
		UpTime:    col.UpTime,
		Index:     col.Index,
		CaseList:  []types.CaseLite{},
	}
}

func caseLite(c domain.InterfaceCase) types.CaseLite {
	return types.CaseLite{
		Id:           c.ID,
		Casename:     c.CaseName,
		Uid:          c.UID,
		ColId:        c.CollectionID,
		Index:        c.Index,
		ProjectId:    c.ProjectID,
		InterfaceId:  c.InterfaceID,
		CaseEnv:      c.CaseEnv,
		ReqParams:    caseKeyValues(c.ReqParams),
		ReqQuery:     caseKeyValues(c.ReqQuery),
		ReqHeaders:   caseKeyValues(c.ReqHeaders),
		ReqBodyType:  c.ReqBodyType,
		ReqBodyForm:  caseKeyValues(c.ReqBodyForm),
		ReqBodyOther: c.ReqBodyOther,
		ResBodyType:  "",
		TestStatus:   c.TestStatus,
		TestResBody:  c.TestResBody,
		MockVerify:   c.MockVerify,
		EnableScript: c.EnableScript,
		TestScript:   c.TestScript,
		AddTime:      c.AddTime,
		UpTime:       c.UpTime,
	}
}

func caseKeyValues(values []domain.CaseKeyValue) []types.CaseKeyValue {
	out := make([]types.CaseKeyValue, 0, len(values))
	for _, item := range values {
		out = append(out, types.CaseKeyValue{Name: item.Name, Value: item.Value, Enable: item.Enable})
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
