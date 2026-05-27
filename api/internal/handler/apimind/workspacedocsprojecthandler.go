package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取或初始化工作区文档项目
func WorkspaceDocsProjectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WorkspaceDocsProjectReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		project, code, msg, err := svcCtx.DocService.EnsureWorkspaceProject(r.Context(), req.WorkspaceId, currentDocActor(r.Context(), svcCtx, r))
		if err != nil || code != 0 {
			writeDocsError(r, w, code, msg, err)
			return
		}
		resp := &types.WorkspaceDocsProjectResp{
			YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: nil},
			Data: types.WorkspaceDocsProject{
				Id:      project.ID,
				Name:    project.Name,
				GroupId: project.GroupID,
				Desc:    project.Desc,
				Kind:    project.Kind,
			},
		}
		resp.YapiResp.Data = resp.Data
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
