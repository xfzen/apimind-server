package apimind

import (
	"encoding/json"

	"apimind/api/internal/types"
	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func colLite(col domain.InterfaceCollection) types.ColLite {
	return types.ColLite{Id: col.ID, Name: col.Name, ProjectId: col.ProjectID, Desc: col.Desc}
}

func caseLite(c domain.InterfaceCase) types.CaseLite {
	return types.CaseLite{Id: c.ID, Name: c.CaseName, Desc: c.TestStatus}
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
