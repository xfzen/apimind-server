package advmock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"apimind/internal/domain"
	mockruntime "apimind/internal/mock"
	"apimind/pkg/yapi/mockjs"
	"apimind/pkg/yapi/mockscript"
	"go.mongodb.org/mongo-driver/bson"
)

type MockStore interface {
	Get(ctx context.Context, interfaceID int64) (*domain.AdvancedMock, error)
	Upsert(ctx context.Context, item *domain.AdvancedMock) error
}

type CaseStore interface {
	Create(ctx context.Context, item *domain.AdvancedMockCase) error
	Get(ctx context.Context, id int64) (*domain.AdvancedMockCase, error)
	FindOne(ctx context.Context, filter bson.M) (*domain.AdvancedMockCase, error)
	ListByInterface(ctx context.Context, interfaceID int64, filter bson.M) ([]domain.AdvancedMockCase, error)
	Update(ctx context.Context, id int64, updates bson.M) error
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	Mocks  MockStore
	Cases  CaseStore
	Script *mockscript.Runner
}

func NewService(mocks MockStore, cases CaseStore, script *mockscript.Runner) *Service {
	return &Service{Mocks: mocks, Cases: cases, Script: script}
}

func (s *Service) GetMock(ctx context.Context, interfaceID int64) (*domain.AdvancedMock, int64, string, error) {
	if interfaceID <= 0 {
		return nil, 408, "缺少interface_id", nil
	}
	item, err := s.Mocks.Get(ctx, interfaceID)
	if err != nil {
		return nil, 0, "", err
	}
	if item == nil {
		return nil, 408, "mock脚本不存在", nil
	}
	return item, 0, "成功！", nil
}

func (s *Service) SaveMock(ctx context.Context, item domain.AdvancedMock) (any, int64, string, error) {
	if item.InterfaceID <= 0 {
		return nil, 408, "缺少interface_id", nil
	}
	if item.ProjectID <= 0 {
		return nil, 408, "缺少project_id", nil
	}
	if err := s.Mocks.Upsert(ctx, &item); err != nil {
		return nil, 0, "", err
	}
	return item, 0, "成功！", nil
}

func (s *Service) ListCases(ctx context.Context, interfaceID int64) ([]domain.AdvancedMockCase, int64, string, error) {
	if interfaceID <= 0 {
		return nil, 400, "缺少 interface_id", nil
	}
	list, err := s.Cases.ListByInterface(ctx, interfaceID, nil)
	if err != nil {
		return nil, 0, "", err
	}
	return list, 0, "成功！", nil
}

func (s *Service) GetCase(ctx context.Context, id int64) (*domain.AdvancedMockCase, int64, string, error) {
	if id <= 0 {
		return nil, 400, "缺少 id", nil
	}
	item, err := s.Cases.Get(ctx, id)
	if err != nil {
		return nil, 0, "", err
	}
	return item, 0, "成功！", nil
}

func (s *Service) SaveCase(ctx context.Context, item domain.AdvancedMockCase) (any, int64, string, error) {
	if item.InterfaceID <= 0 {
		return nil, 408, "缺少interface_id", nil
	}
	if item.ProjectID <= 0 {
		return nil, 408, "缺少project_id", nil
	}
	if strings.TrimSpace(item.ResBody) == "" {
		return nil, 408, "请输入 Response Body", nil
	}
	if item.Code == 0 {
		item.Code = http.StatusOK
	}
	if !validHTTPCode(item.Code) {
		return nil, 408, "非法的 httpCode", nil
	}
	if !item.CaseEnable {
		item.CaseEnable = true
	}
	filter := bson.M{"project_id": item.ProjectID, "interface_id": item.InterfaceID, "ip_enable": item.IPEnable}
	for key, value := range item.Params {
		filter["params."+key] = value
	}
	if item.IPEnable {
		filter["ip"] = item.IP
	}
	repeat, err := s.Cases.FindOne(ctx, filter)
	if err != nil {
		return nil, 0, "", err
	}
	if repeat != nil && repeat.ID != item.ID {
		return nil, 400, "已存在的期望", nil
	}
	if item.ID > 0 {
		updates := bson.M{
			"interface_id": item.InterfaceID,
			"project_id":   item.ProjectID,
			"ip_enable":    item.IPEnable,
			"ip":           item.IP,
			"name":         item.Name,
			"code":         item.Code,
			"delay":        item.Delay,
			"headers":      item.Headers,
			"params":       item.Params,
			"uid":          item.UID,
			"res_body":     item.ResBody,
			"case_enable":  item.CaseEnable,
		}
		if err := s.Cases.Update(ctx, item.ID, updates); err != nil {
			return nil, 0, "", err
		}
		return item, 0, "成功！", nil
	}
	if err := s.Cases.Create(ctx, &item); err != nil {
		return nil, 0, "", err
	}
	return item, 0, "成功！", nil
}

func (s *Service) DeleteCase(ctx context.Context, id int64) (any, int64, string, error) {
	if id <= 0 {
		return nil, 408, "缺少 id", nil
	}
	if err := s.Cases.Delete(ctx, id); err != nil {
		return nil, 0, "", err
	}
	return map[string]any{"ok": 1}, 0, "成功！", nil
}

func (s *Service) HideCase(ctx context.Context, id int64, enable bool) (any, int64, string, error) {
	if id <= 0 {
		return nil, 408, "缺少 id", nil
	}
	if err := s.Cases.Update(ctx, id, bson.M{"case_enable": enable}); err != nil {
		return nil, 0, "", err
	}
	return map[string]any{"ok": 1}, 0, "成功！", nil
}

func (s *Service) AfterMock(ctx context.Context, mc *mockruntime.Context) error {
	if s == nil || s.Cases == nil || s.Mocks == nil {
		return nil
	}
	iface, ok := mc.InterfaceData.(*domain.Interface)
	if !ok || iface == nil {
		return nil
	}
	req, _ := mc.Request.(mockruntime.RequestData)
	if matched, err := s.matchCase(ctx, iface.ID, req); err != nil {
		return err
	} else if matched != nil {
		var parsed any
		if err := json.Unmarshal([]byte(matched.ResBody), &parsed); err != nil {
			parsed = matched.ResBody
		}
		mocked, err := mockjs.MockTemplate(parsed, 0)
		if err != nil {
			return err
		}
		mc.MockJSON = mocked
		mc.ResHeader = headersToMap(matched.Headers)
		mc.HTTPCode = matched.Code
		mc.DelayMillis = matched.Delay
		return nil
	}
	data, err := s.Mocks.Get(ctx, iface.ID)
	if err != nil {
		return err
	}
	if data == nil || !data.Enable || strings.TrimSpace(data.MockScript) == "" {
		return nil
	}
	if s.Script == nil {
		return errors.New("advanced mock script runner is not configured")
	}
	got, err := s.Script.Run(ctx, map[string]any{
		"projectData":   mc.ProjectData,
		"interfaceData": mc.InterfaceData,
		"request":       mc.Request,
		"mockJson":      mc.MockJSON,
		"resHeader":     mc.ResHeader,
		"httpCode":      mc.HTTPCode,
		"delay":         mc.DelayMillis,
	}, data.MockScript)
	if err != nil {
		return err
	}
	mc.MockJSON = got["mockJson"]
	if headers, ok := got["resHeader"].(map[string]any); ok {
		mc.ResHeader = headers
	}
	if code, ok := asInt(got["httpCode"]); ok {
		mc.HTTPCode = code
	}
	if delay, ok := asInt(got["delay"]); ok {
		mc.DelayMillis = delay
	}
	return nil
}

func (s *Service) matchCase(ctx context.Context, interfaceID int64, req mockruntime.RequestData) (*domain.AdvancedMockCase, error) {
	reqParams := requestParams(req)
	ip := clientIP(req)
	list, err := s.Cases.ListByInterface(ctx, interfaceID, bson.M{"ip_enable": true, "ip": ip})
	if err != nil {
		return nil, err
	}
	matched := bestCaseMatch(list, reqParams)
	if matched != nil {
		return matched, nil
	}
	list, err = s.Cases.ListByInterface(ctx, interfaceID, bson.M{"ip_enable": false})
	if err != nil {
		return nil, err
	}
	return bestCaseMatch(list, reqParams), nil
}

func bestCaseMatch(list []domain.AdvancedMockCase, req bson.M) *domain.AdvancedMockCase {
	var best *domain.AdvancedMockCase
	bestScore := -1
	for i := range list {
		item := &list[i]
		if !item.CaseEnable || !deepMatch(req, item.Params) {
			continue
		}
		score := len(item.Params)
		if score > bestScore {
			best = item
			bestScore = score
		}
	}
	return best
}

func requestParams(req mockruntime.RequestData) bson.M {
	out := bson.M{}
	for k, v := range req.Query {
		out[k] = v
	}
	if body, ok := req.Body.(map[string]any); ok {
		for k, v := range body {
			out[k] = v
		}
	}
	return out
}

func clientIP(req mockruntime.RequestData) string {
	if req.HTTPRequest == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(req.HTTPRequest.RemoteAddr)
	if err == nil {
		return host
	}
	return req.HTTPRequest.RemoteAddr
}

func deepMatch(req bson.M, expected bson.M) bool {
	for key, value := range expected {
		if fmt.Sprint(req[key]) != fmt.Sprint(value) {
			return false
		}
	}
	return true
}

func headersToMap(headers []domain.CaseKeyValue) map[string]any {
	out := map[string]any{"Set-Cookie": []string{}}
	for _, item := range headers {
		if item.Name == "Set-Cookie" {
			out["Set-Cookie"] = append(out["Set-Cookie"].([]string), item.Value)
			continue
		}
		out[item.Name] = item.Value
	}
	return out
}

func validHTTPCode(code int) bool {
	return code >= 100 && code <= 599
}

func asInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}
