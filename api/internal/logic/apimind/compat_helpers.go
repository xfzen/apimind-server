package apimind

import (
	"apimind/api/internal/types"
	"apimind/internal/domain"
)

func okResp(data any) types.YapiResp {
	return types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: data}
}

func notFoundResp(msg string) types.YapiResp {
	return types.YapiResp{Errcode: 404, Errmsg: msg, Data: nil}
}

func groupLite(g domain.Group) types.GroupLite {
	return types.GroupLite{
		Id:        g.ID,
		GroupName: g.Name,
	}
}

func groupInfo(g *domain.Group) types.GroupInfo {
	if g == nil {
		return types.GroupInfo{}
	}
	return types.GroupInfo{
		Id:        g.ID,
		GroupName: g.Name,
		GroupDesc: g.Description,
		Role:      "owner",
	}
}

func projectLite(p domain.Project) types.ProjectLite {
	return types.ProjectLite{
		Id:      p.ID,
		Name:    p.Name,
		GroupId: p.GroupID,
		Desc:    p.Desc,
		Icon:    p.Icon,
		Color:   p.Color,
	}
}

func logItem(log domain.Log) types.LogItem {
	return types.LogItem{
		Id:       log.ID,
		Type:     log.Type,
		Uid:      log.UID,
		Username: log.Username,
		Content:  log.Content,
		AddTime:  log.AddTime,
	}
}
