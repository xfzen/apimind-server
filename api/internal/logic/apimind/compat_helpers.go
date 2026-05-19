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

func userLite(u domain.User) types.UserLite {
	return types.UserLite{
		Id:       u.ID,
		Uid:      u.ID,
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
		AddTime:  u.AddTime,
		UpTime:   u.UpTime,
	}
}

func userInfoDetail(u *domain.User) types.UserInfo {
	if u == nil {
		return types.UserInfo{}
	}
	return types.UserInfo{
		Id:       u.ID,
		Uid:      u.ID,
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
		Type:     u.Type,
		Study:    u.Study,
		AddTime:  u.AddTime,
		UpTime:   u.UpTime,
	}
}

func groupMemberLite(m domain.GroupMember) types.GroupMemberLite {
	return types.GroupMemberLite{Id: m.UID, Username: m.Username, Role: m.Role}
}

func projectMemberLite(m domain.ProjectMember) types.MemberLite {
	return types.MemberLite{Id: m.UID, Username: m.Username, Role: m.Role}
}

func projectDetail(p *domain.Project) types.ProjectDetail {
	if p == nil {
		return types.ProjectDetail{}
	}
	return types.ProjectDetail{
		Id:           p.ID,
		Name:         p.Name,
		Basepath:     p.BasePath,
		ProjectType:  p.ProjectType,
		PrdHost:      "",
		Desc:         p.Desc,
		GroupId:      p.GroupID,
		GroupName:    "",
		Protocol:     "",
		Icon:         p.Icon,
		Color:        p.Color,
		SwitchNotice: p.SwitchNotice,
		Tag:          projectTags(p.Tag),
	}
}

func projectTags(tags []domain.ProjectTag) []types.ProjectTag {
	out := make([]types.ProjectTag, 0, len(tags))
	for _, tag := range tags {
		out = append(out, types.ProjectTag{Name: tag.Name, Color: tag.Desc})
	}
	return out
}

func domainProjectTags(tags []types.ProjectTag) []domain.ProjectTag {
	out := make([]domain.ProjectTag, 0, len(tags))
	for _, tag := range tags {
		out = append(out, domain.ProjectTag{Name: tag.Name, Desc: tag.Color})
	}
	return out
}

func interfaceLite(iface domain.Interface) types.InterfaceLite {
	return types.InterfaceLite{
		Id:        iface.ID,
		Title:     iface.Title,
		Path:      iface.Path,
		Method:    iface.Method,
		Catid:     iface.CatID,
		ProjectId: iface.ProjectID,
	}
}

func interfaceDetail(iface *domain.Interface) types.InterfaceDetail {
	if iface == nil {
		return types.InterfaceDetail{}
	}
	return types.InterfaceDetail{
		InterfaceLite: interfaceLite(*iface),
		Desc:          iface.Desc,
		ReqBody:       iface.ReqBodyOther,
		ResBody:       iface.ResBody,
	}
}

func interfaceList(list []domain.Interface) []types.InterfaceLite {
	out := make([]types.InterfaceLite, 0, len(list))
	for _, item := range list {
		out = append(out, interfaceLite(item))
	}
	return out
}

func interfaceCategoryLite(cat domain.InterfaceCategory) types.InterfaceCategoryLite {
	return types.InterfaceCategoryLite{
		Id:        cat.ID,
		Name:      cat.Name,
		Desc:      cat.Desc,
		ProjectId: cat.ProjectID,
		Index:     cat.Index,
	}
}

func interfaceOpenLite(iface domain.Interface, basePath string) types.InterfaceOpenLite {
	return types.InterfaceOpenLite{
		InterfaceLite: interfaceLite(iface),
		Basepath:      basePath,
	}
}

func pageReq(page, limit int64) (int64, int64) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return page, limit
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
