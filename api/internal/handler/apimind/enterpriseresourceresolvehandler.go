// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Resolve one authorized product resource
func EnterpriseResourceResolveHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EnterpriseResourceReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		delegation, ok := verifyEnterpriseResourceDelegation(r, req.Delegation, svcCtx)
		if !ok {
			writeEnterpriseResourceDenial(w, http.StatusUnauthorized)
			return
		}
		resource, err := svcCtx.ECPResources.ResolveResource(r.Context(), delegation.ActorPrincipalID, delegation.RequestedAction, req.ResourceType, req.ResourceID)
		if err != nil {
			writeEnterpriseResourceError(w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, &types.EnterpriseResourceResp{Resource: enterpriseResourceItem(resource)})
	}
}
