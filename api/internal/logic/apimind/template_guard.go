package apimind

import (
	"context"
	"reflect"
	"strings"

	"apimind/api/internal/types"
	"apimind/internal/domain"
)

type projectGetter interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
}

type groupGetter interface {
	Get(ctx context.Context, id int64) (*domain.Group, error)
}

type categoryGetter interface {
	Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error)
}

type interfaceGetter interface {
	Get(ctx context.Context, id int64) (*domain.Interface, error)
}

func rejectTemplateProjectWrite(ctx context.Context, projects projectGetter, projectID int64) (bool, types.YapiResp, error) {
	if projectID <= 0 {
		return false, types.YapiResp{}, nil
	}
	if isNilStore(projects) {
		return false, types.YapiResp{}, nil
	}
	project, err := projects.Get(ctx, projectID)
	if err != nil {
		return false, types.YapiResp{}, err
	}
	if project != nil && strings.TrimSpace(project.Kind) == "template" {
		return true, templateGuardResp(), nil
	}
	return false, types.YapiResp{}, nil
}

func rejectTemplateInterfaceWrite(ctx context.Context, interfaces interfaceGetter, projects projectGetter, interfaceID int64) (bool, types.YapiResp, error) {
	if interfaceID <= 0 {
		return false, types.YapiResp{}, nil
	}
	if isNilStore(interfaces) {
		return false, types.YapiResp{}, nil
	}
	iface, err := interfaces.Get(ctx, interfaceID)
	if err != nil {
		return false, types.YapiResp{}, err
	}
	if iface == nil {
		return false, types.YapiResp{}, nil
	}
	return rejectTemplateProjectWrite(ctx, projects, iface.ProjectID)
}

func rejectTemplateCategoryWrite(ctx context.Context, categories categoryGetter, projects projectGetter, catID int64) (bool, types.YapiResp, error) {
	if catID <= 0 {
		return false, types.YapiResp{}, nil
	}
	if isNilStore(categories) {
		return false, types.YapiResp{}, nil
	}
	cat, err := categories.Get(ctx, catID)
	if err != nil {
		return false, types.YapiResp{}, err
	}
	if cat == nil {
		return false, types.YapiResp{}, nil
	}
	return rejectTemplateProjectWrite(ctx, projects, cat.ProjectID)
}

func rejectSystemWorkspaceWrite(ctx context.Context, groups groupGetter, groupID int64) (bool, types.YapiResp, error) {
	if groupID <= 0 {
		return false, types.YapiResp{}, nil
	}
	if isNilStore(groups) {
		return false, types.YapiResp{}, nil
	}
	group, err := groups.Get(ctx, groupID)
	if err != nil {
		return false, types.YapiResp{}, err
	}
	if group != nil && (group.Type == "system" || group.Hidden) {
		return true, templateGuardResp(), nil
	}
	return false, types.YapiResp{}, nil
}

func templateGuardResp() types.YapiResp {
	return types.YapiResp{Errcode: 403, Errmsg: "系统模板资源只能通过模板专用 API 修改", Data: nil}
}

func isNilStore(store any) bool {
	if store == nil {
		return true
	}
	value := reflect.ValueOf(store)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
