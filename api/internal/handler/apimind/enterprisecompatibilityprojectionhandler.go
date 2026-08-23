// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	ecpintegration "apimind/internal/ecp"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Apply one idempotent compatibility member projection
func EnterpriseCompatibilityProjectionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EnterpriseCompatibilityProjectionReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if svcCtx == nil || svcCtx.ECPProjection == nil {
			writeEnterpriseProjectionError(w, http.StatusServiceUnavailable)
			return
		}
		delegation, ok := verifyEnterpriseDelegation(r, req.Delegation, svcCtx.ECPCallbacks)
		if !ok {
			writeEnterpriseProjectionError(w, http.StatusUnauthorized)
			return
		}
		expectedAction := ""
		switch req.ResourceType {
		case "workspace":
			expectedAction = "workspace.member.manage"
		case "project":
			expectedAction = "project.member.manage"
		}
		if expectedAction == "" || delegation.OperationID != req.OperationID || delegation.ResourceType != req.ResourceType || delegation.ResourceID != req.ResourceID || delegation.RequestedAction != expectedAction {
			writeEnterpriseProjectionError(w, http.StatusForbidden)
			return
		}
		payload, err := base64.StdEncoding.DecodeString(req.Payload)
		if err != nil {
			payload, err = base64.RawURLEncoding.DecodeString(req.Payload)
		}
		if err != nil {
			writeEnterpriseProjectionError(w, http.StatusBadRequest)
			return
		}
		applied, err := svcCtx.ECPProjection.Apply(r.Context(), ecpintegration.CompatibilityProjection{
			OperationID: req.OperationID, ResourceType: req.ResourceType, ResourceID: req.ResourceID,
			PayloadHash: req.PayloadHash, Payload: payload,
		})
		if err != nil {
			switch {
			case errors.Is(err, ecpintegration.ErrProjectionConflict):
				writeEnterpriseProjectionError(w, http.StatusConflict)
			case errors.Is(err, ecpintegration.ErrResourceNotFound):
				writeEnterpriseProjectionError(w, http.StatusNotFound)
			default:
				writeEnterpriseProjectionError(w, http.StatusBadRequest)
			}
			return
		}
		httpx.OkJsonCtx(r.Context(), w, &types.EnterpriseCompatibilityProjectionResp{Applied: applied})
	}
}

func writeEnterpriseProjectionError(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"reason": "projection_rejected"})
}
