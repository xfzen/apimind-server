// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Flush the durable product audit outbox during offboarding
func EnterpriseAuditFlushHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EnterpriseAuditFlushReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		delegation, ok := verifyEnterpriseDelegation(r, req.Delegation, svcCtx.ECPCallbacks)
		if !ok || delegation.RequestedAction != "audit.flush" || delegation.ResourceType != "instance" || delegation.ResourceID != svcCtx.Config.Enterprise.InstanceID {
			writeEnterpriseProjectionError(w, http.StatusForbidden)
			return
		}
		if svcCtx.ECPAuditDispatcher == nil || svcCtx.ECPAuditDispatcher.Flush(r.Context()) != nil {
			writeEnterpriseProjectionError(w, http.StatusServiceUnavailable)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, &types.EnterpriseAuditFlushResp{Flushed: true})
	}
}
