package apimind

import (
	"fmt"
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取我的个人分组
func GetMyGroupHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := uidFromRequest(r)
		if !ok {
			httpx.OkJsonCtx(r.Context(), w, types.GroupMyGroupResp{
				YapiResp: types.YapiResp{Errcode: 40011, Errmsg: "请登录...", Data: nil},
			})
			return
		}
		group, code, msg, err := svcCtx.GroupService.EnsurePrivateGroup(r.Context(), uid)
		if err == nil && code == 0 && group != nil {
			if svcCtx.DocService == nil {
				err = fmt.Errorf("workspace docs service is not initialized")
			} else {
				actor := currentDocActor(r.Context(), svcCtx, r)
				actor.ScopeRole = docsvc.RoleOwner
				_, code, msg, err = svcCtx.DocService.EnsureWorkspaceProject(r.Context(), group.ID, actor)
			}
		}
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			data := handlerGroupInfo(group)
			resp := &types.GroupMyGroupResp{
				YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: data},
				Data:     data,
			}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func handlerGroupInfo(group *domain.Group) types.GroupInfo {
	if group == nil {
		return types.GroupInfo{}
	}
	return types.GroupInfo{
		Id:        group.ID,
		GroupName: group.Name,
		GroupDesc: group.Description,
		Role:      "owner",
		Typ:       group.Type,
		Uid:       group.UID,
		CustomField1: types.GroupCustomField{
			Name:   group.CustomField.Name,
			Enable: group.CustomField.Enable,
		},
	}
}
