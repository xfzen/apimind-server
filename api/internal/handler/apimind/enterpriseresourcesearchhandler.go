// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	ecpintegration "apimind/internal/ecp"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Search product resources through an ECP machine credential and signed delegation
func EnterpriseResourceSearchHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EnterpriseResourceSearchReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		delegation, ok := verifyEnterpriseResourceDelegation(r, req.Delegation, svcCtx)
		if !ok {
			writeEnterpriseResourceDenial(w, http.StatusUnauthorized)
			return
		}
		resources, err := svcCtx.ECPResources.SearchResources(r.Context(), ecpintegration.DelegatedSearch{
			ActorPrincipalID: delegation.ActorPrincipalID, RequestedAction: delegation.RequestedAction,
			ResourceType: req.ResourceType, Query: req.Query, Limit: req.Limit,
		})
		if err != nil {
			writeEnterpriseResourceError(w, err)
			return
		}
		items := make([]types.EnterpriseResourceItem, len(resources))
		for index := range resources {
			items[index] = enterpriseResourceItem(resources[index])
		}
		httpx.OkJsonCtx(r.Context(), w, &types.EnterpriseResourceSearchResp{Resources: items})
	}
}
