package apimind

import (
	"context"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SearchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 项目/分组/接口搜索
func NewSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchLogic {
	return &SearchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SearchLogic) Search(req *types.ProjectSearchReq) (resp *types.ProjectSearchResp, err error) {
	keyword := strings.TrimSpace(req.Q)
	if keyword == "" {
		return &types.ProjectSearchResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "No keyword.", Data: nil}}, nil
	}
	projects, err := l.svcCtx.Projects.Search(l.ctx, keyword, 10)
	if err != nil {
		return nil, err
	}
	groups, err := l.svcCtx.Groups.Search(l.ctx, keyword, 10)
	if err != nil {
		return nil, err
	}
	interfaces, err := l.svcCtx.Interfaces.Search(l.ctx, keyword, 10)
	if err != nil {
		return nil, err
	}

	projectList := make([]map[string]any, 0, len(projects))
	for _, project := range projects {
		projectList = append(projectList, map[string]any{
			"_id":      project.ID,
			"name":     project.Name,
			"basepath": project.BasePath,
			"uid":      project.UID,
			"env":      project.Env,
			"members":  project.Members,
			"groupId":  project.GroupID,
			"upTime":   project.UpTime,
			"addTime":  project.AddTime,
		})
	}
	groupList := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		groupList = append(groupList, map[string]any{
			"_id":       group.ID,
			"uid":       group.UID,
			"groupName": group.Name,
			"groupDesc": group.Description,
			"addTime":   group.AddTime,
			"upTime":    group.UpTime,
		})
	}
	interfaceList := make([]map[string]any, 0, len(interfaces))
	for _, iface := range interfaces {
		interfaceList = append(interfaceList, map[string]any{
			"_id":       iface.ID,
			"uid":       iface.UID,
			"title":     iface.Title,
			"projectId": iface.ProjectID,
			"addTime":   iface.AddTime,
			"upTime":    iface.UpTime,
		})
	}
	data := map[string]any{
		"project":   projectList,
		"group":     groupList,
		"interface": interfaceList,
	}
	return &types.ProjectSearchResp{YapiResp: types.YapiResp{Errcode: 0, Errmsg: "ok", Data: data}, Data: data}, nil
}
