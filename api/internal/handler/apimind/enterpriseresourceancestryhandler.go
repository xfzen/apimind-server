// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Resolve the authorized product resource ancestry
func EnterpriseResourceAncestryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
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
		resources, err := svcCtx.ECPResources.GetResourceAncestry(r.Context(), delegation.ActorPrincipalID, delegation.RequestedAction, req.ResourceType, req.ResourceID)
		if err != nil {
			writeEnterpriseResourceError(w, err)
			return
		}
		items := make([]types.EnterpriseResourceItem, len(resources))
		for index := range resources {
			items[index] = enterpriseResourceItem(resources[index])
		}
		httpx.OkJsonCtx(r.Context(), w, &types.EnterpriseResourceAncestryResp{Resources: items})
	}
}
