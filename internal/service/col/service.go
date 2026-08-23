package col

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"apimind/internal/domain"
	mockruntime "apimind/internal/mock"
	"apimind/pkg/yapi/mockscript"

	"go.mongodb.org/mongo-driver/bson"
)

type Service struct {
	Projects    ProjectRepository
	Collections CollectionRepository
	Cases       CaseRepository
	Interfaces  InterfaceRepository
	Tokens      TokenRepository
	Runner      *mockruntime.ClientRunner
	Script      *mockscript.Runner
}

type ProjectRepository interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
}

type CollectionRepository interface {
	Get(ctx context.Context, id int64) (*domain.InterfaceCollection, error)
}

type CaseRepository interface {
	ListByCollection(ctx context.Context, collectionID int64, projection bson.M) ([]domain.InterfaceCase, error)
}

type InterfaceRepository interface {
	Get(ctx context.Context, id int64) (*domain.Interface, error)
}

type TokenRepository interface {
	FindProjectIDByToken(ctx context.Context, token string) (int64, error)
}

func NewService(timeout time.Duration, projects ProjectRepository, collections CollectionRepository, cases CaseRepository, interfaces InterfaceRepository, tokens TokenRepository) *Service {
	return &Service{
		Projects:    projects,
		Collections: collections,
		Cases:       cases,
		Interfaces:  interfaces,
		Tokens:      tokens,
		Runner:      mockruntime.NewClientRunner(timeout),
		Script:      mockscript.NewRunner(mockscript.SandboxConfig{Enabled: true, Timeout: timeout}),
	}
}

func (s *Service) RunScript(ctx context.Context, responseJSON, recordsJSON, script, paramsJSON string, colID, interfaceID int64) (map[string]any, error) {
	var response any
	_ = json.Unmarshal([]byte(emptyObject(responseJSON)), &response)
	var records any
	_ = json.Unmarshal([]byte(emptyArray(recordsJSON)), &records)
	var params any
	_ = json.Unmarshal([]byte(emptyObject(paramsJSON)), &params)
	vars := map[string]any{
		"response":    response,
		"records":     records,
		"params":      params,
		"colId":       colID,
		"interfaceId": interfaceID,
		"result":      response,
	}
	return s.Script.Run(ctx, vars, script)
}

func (s *Service) RunAutoTest(ctx context.Context, collectionID int64, token, origin string) (map[string]any, int64, string, error) {
	if s.Tokens == nil || s.Collections == nil || s.Cases == nil || s.Interfaces == nil || s.Projects == nil {
		return nil, 500, "collection runner is not configured", nil
	}
	projectID, err := s.Tokens.FindProjectIDByToken(ctx, token)
	if err != nil {
		return nil, 40022, err.Error(), nil
	}
	if projectID == 0 {
		return nil, 40022, "token 验证失败", nil
	}
	return s.RunAutoTestForProject(ctx, collectionID, projectID, origin)
}

func (s *Service) RunAutoTestForProject(ctx context.Context, collectionID, projectID int64, origin string) (map[string]any, int64, string, error) {
	if s.Collections == nil || s.Cases == nil || s.Interfaces == nil || s.Projects == nil {
		return nil, 500, "collection runner is not configured", nil
	}
	col, err := s.Collections.Get(ctx, collectionID)
	if err != nil {
		return nil, 40022, err.Error(), nil
	}
	if col == nil {
		return nil, 40022, "id值不存在", nil
	}
	project, err := s.Projects.Get(ctx, projectID)
	if err != nil {
		return nil, 40022, err.Error(), nil
	}
	if project == nil || col.ProjectID != projectID {
		return nil, 40022, "token 验证失败", nil
	}
	cases, err := s.Cases.ListByCollection(ctx, collectionID, nil)
	if err != nil {
		return nil, 0, "", err
	}
	baseURL := fmt.Sprintf("%s/mock/%d%s", origin, projectID, project.BasePath)
	list := make([]mockruntime.RunResult, 0, len(cases))
	for _, item := range cases {
		iface, err := s.Interfaces.Get(ctx, item.InterfaceID)
		if err != nil {
			return nil, 0, "", err
		}
		if iface == nil {
			list = append(list, mockruntime.RunResult{ID: item.ID, Name: item.CaseName, Code: 404, Valid: false, StatusText: "interface not found"})
			continue
		}
		result, err := s.Runner.RunCase(ctx, baseURL, item, *iface)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, 0, "", err
			}
			result = mockruntime.RunResult{ID: item.ID, Name: item.CaseName, Code: 400, Valid: false, StatusText: err.Error()}
		}
		list = append(list, result)
	}
	success, failed := 0, 0
	for _, item := range list {
		if item.Valid {
			success++
		} else {
			failed++
		}
	}
	msg := fmt.Sprintf("一共 %d 测试用例，%d 个验证通过， %d 个未通过。", len(list), success, failed)
	if failed == 0 {
		msg = fmt.Sprintf("一共 %d 测试用例，全部验证通过", len(list))
	}
	return map[string]any{
		"message": map[string]any{
			"msg":        msg,
			"len":        len(list),
			"successNum": success,
			"failedNum":  failed,
		},
		"numbs": len(list),
		"list":  list,
	}, 0, "", nil
}

func emptyObject(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}

func emptyArray(s string) string {
	if s == "" {
		return "[]"
	}
	return s
}
