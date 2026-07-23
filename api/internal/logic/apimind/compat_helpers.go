package apimind

import (
	"encoding/json"
	"strconv"
	"strings"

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
		GroupDesc: g.Description,
		Role:      "owner",
		Typ:       g.Type,
		Hidden:    g.Hidden,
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
		Typ:       g.Type,
		Hidden:    g.Hidden,
		Uid:       g.UID,
		CustomField1: types.GroupCustomField{
			Name:   g.CustomField.Name,
			Enable: g.CustomField.Enable,
		},
	}
}

func projectLite(p domain.Project) types.ProjectLite {
	return types.ProjectLite{
		Id:          p.ID,
		Name:        p.Name,
		GroupId:     p.GroupID,
		Desc:        p.Desc,
		Icon:        p.Icon,
		Color:       p.Color,
		ProjectType: p.ProjectType,
		Kind:        projectKind(p.Kind),
		Basepath:    p.BasePath,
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
		YapiId:   u.ID,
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
	return types.GroupMemberLite{Id: m.UID, Username: m.Username, Email: m.Email, Role: m.Role}
}

func projectMemberLite(m domain.ProjectMember) types.MemberLite {
	return types.MemberLite{Id: m.UID, Username: m.Username, Email: m.Email, Role: m.Role, EmailNotice: m.EmailNotice}
}

func projectDetail(p *domain.Project) types.ProjectDetail {
	if p == nil {
		return types.ProjectDetail{}
	}
	return types.ProjectDetail{
		Id:                p.ID,
		Uid:               p.UID,
		Name:              p.Name,
		Basepath:          p.BasePath,
		ProjectType:       p.ProjectType,
		Kind:              projectKind(p.Kind),
		PrdHost:           "",
		Desc:              p.Desc,
		GroupId:           p.GroupID,
		GroupName:         "",
		Protocol:          "",
		Icon:              p.Icon,
		Color:             p.Color,
		SwitchNotice:      p.SwitchNotice,
		Members:           projectMembers(p.Members),
		Env:               projectEnv(p.Env),
		AddTime:           p.AddTime,
		UpTime:            p.UpTime,
		PreScript:         p.PreScript,
		AfterScript:       p.AfterScript,
		ProjectMockScript: p.ProjectMockScript,
		IsMockOpen:        p.IsMockOpen,
		Strice:            p.Strict,
		IsJson5:           p.IsJSON5,
		Tag:               projectTags(p.Tag),
		Cat:               []types.InterfaceCategoryLite{},
		Role:              "owner",
	}
}

func projectKind(kind string) string {
	if strings.TrimSpace(kind) == "" {
		return "api"
	}
	return strings.TrimSpace(kind)
}

func projectMembers(members []domain.ProjectMember) []types.MemberLite {
	out := make([]types.MemberLite, 0, len(members))
	for _, member := range members {
		out = append(out, projectMemberLite(member))
	}
	return out
}

func yapiMemberRole(role string) string {
	switch role {
	case "owner", "dev", "guest":
		return role
	default:
		return "dev"
	}
}

func projectEnv(envs []domain.ProjectEnv) []types.ProjectEnv {
	if len(envs) == 0 {
		return []types.ProjectEnv{{
			Name:   "local",
			Domain: "http://127.0.0.1",
			Header: []interface{}{},
			Global: []types.ProjectEnvGlobal{},
		}}
	}
	out := make([]types.ProjectEnv, 0, len(envs))
	for _, env := range envs {
		globals := make([]types.ProjectEnvGlobal, 0, len(env.Global))
		for _, item := range env.Global {
			globals = append(globals, types.ProjectEnvGlobal{Name: item.Name, Value: item.Value})
		}
		header := make([]interface{}, 0, len(env.Header))
		for _, item := range env.Header {
			header = append(header, item)
		}
		out = append(out, types.ProjectEnv{Name: env.Name, Domain: env.Domain, Header: header, Global: globals})
	}
	return out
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
	tags := iface.Tag
	if tags == nil {
		tags = []string{}
	}
	return types.InterfaceLite{
		Id:        iface.ID,
		Title:     iface.Title,
		Path:      iface.Path,
		Method:    iface.Method,
		Catid:     iface.CatID,
		ProjectId: iface.ProjectID,
		Uid:       iface.UID,
		Status:    iface.Status,
		Tag:       tags,
		ApiOpened: iface.APIOpened,
		Index:     iface.Index,
		AddTime:   iface.AddTime,
		UpTime:    iface.UpTime,
	}
}

func interfaceDetail(iface *domain.Interface) types.InterfaceDetail {
	if iface == nil {
		return types.InterfaceDetail{}
	}
	return types.InterfaceDetail{
		InterfaceLite:       interfaceLite(*iface),
		Desc:                iface.Desc,
		Markdown:            iface.Markdown,
		ReqQuery:            interfaceKeyValues(iface.ReqQuery),
		ReqHeaders:          interfaceKeyValues(iface.ReqHeaders),
		ReqParams:           interfaceParams(iface.ReqParams),
		ReqBodyType:         iface.ReqBodyType,
		ReqBody:             iface.ReqBodyOther,
		ReqBodyForm:         interfaceKeyValues(iface.ReqBodyForm),
		ReqBodyOther:        iface.ReqBodyOther,
		ReqBodyIsJsonSchema: iface.ReqBodyIsJSONSchema,
		ResBodyType:         iface.ResBodyType,
		ResBody:             iface.ResBody,
		ResBodyIsJsonSchema: iface.ResBodyIsJSONSchema,
		QueryPath:           iface.QueryPath,
		Typ:                 iface.Type,
		ApiOpened:           iface.APIOpened,
		CustomFieldValue:    iface.CustomFieldValue,
	}
}

func interfaceKeyValues(values []domain.InterfaceKeyValue) []types.InterfaceSaveKeyValue {
	out := make([]types.InterfaceSaveKeyValue, 0, len(values))
	for _, item := range values {
		out = append(out, types.InterfaceSaveKeyValue{
			Name:     item.Name,
			Value:    item.Value,
			Example:  item.Example,
			Desc:     item.Desc,
			Required: item.Required,
			Typ:      item.Type,
		})
	}
	return out
}

func interfaceParams(values []domain.InterfaceSimpleParam) []types.InterfaceSaveParam {
	out := make([]types.InterfaceSaveParam, 0, len(values))
	for _, item := range values {
		out = append(out, types.InterfaceSaveParam{Name: item.Name, Desc: item.Desc, Example: item.Example})
	}
	return out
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

func pageTotal(count, limit int64) int64 {
	if limit <= 0 {
		return 0
	}
	total := count / limit
	if count%limit != 0 {
		total++
	}
	return total
}

func parseFlexibleInt64(value any) int64 {
	switch v := value.(type) {
	case nil:
		return 0
	case int:
		return int64(v)
	case int8:
		return int64(v)
	case int16:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case uint:
		return int64(v)
	case uint8:
		return int64(v)
	case uint16:
		return int64(v)
	case uint32:
		return int64(v)
	case uint64:
		if v > uint64(^uint64(0)>>1) {
			return 0
		}
		return int64(v)
	case float64:
		return int64(v)
	case float32:
		return int64(v)
	case json.Number:
		parsed, _ := v.Int64()
		return parsed
	case string:
		return parseInt64String(v)
	default:
		return 0
	}
}

func parseFlexibleInt64List(values []string) []int64 {
	ids := make([]int64, 0, len(values))
	for _, value := range values {
		id := parseInt64String(value)
		if id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func parseInt64String(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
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
