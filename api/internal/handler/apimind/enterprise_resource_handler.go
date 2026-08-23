package apimind

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	ecpintegration "apimind/internal/ecp"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

func verifyEnterpriseResourceDelegation(r *http.Request, value types.EnterpriseSignedDelegation, svcCtx *svc.ServiceContext) (connectorv1.Delegation, bool) {
	if svcCtx == nil || svcCtx.ECPResources == nil {
		return connectorv1.Delegation{}, false
	}
	return verifyEnterpriseDelegation(r, value, svcCtx.ECPCallbacks)
}

func verifyEnterpriseDelegation(r *http.Request, value types.EnterpriseSignedDelegation, callbacks *ecpintegration.CallbackSecurity) (connectorv1.Delegation, bool) {
	if callbacks == nil {
		return connectorv1.Delegation{}, false
	}
	payload, err := base64.StdEncoding.DecodeString(value.Payload)
	if err != nil {
		payload, err = base64.RawURLEncoding.DecodeString(value.Payload)
	}
	if err != nil {
		return connectorv1.Delegation{}, false
	}
	delegation, err := callbacks.Verify(r.Context(), r.Header, connectorv1.SignedDelegation{
		Algorithm: value.Algorithm, KeyID: value.KeyID, Payload: payload, Signature: value.Signature,
	})
	return delegation, err == nil
}

func enterpriseResourceItem(value ecpintegration.Resource) types.EnterpriseResourceItem {
	parentID := ""
	if value.Parent != nil {
		parentID = value.Parent.ID
	}
	return types.EnterpriseResourceItem{Type: value.Type, ID: value.ID, DisplayName: value.DisplayName, ParentID: parentID, Version: value.Version}
}

func writeEnterpriseResourceDenial(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"reason": "resource_not_visible"})
}

func writeEnterpriseResourceError(w http.ResponseWriter, err error) {
	if errors.Is(err, ecpintegration.ErrResourceNotFound) {
		writeEnterpriseResourceDenial(w, http.StatusNotFound)
		return
	}
	http.Error(w, "resource callback unavailable", http.StatusBadGateway)
}
