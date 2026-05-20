package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetAdvMockHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdvMockReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := apimind.GetAdvMock(r.Context(), svcCtx, &req)
		writeYapiResp(r, w, resp, err)
	}
}

func SaveAdvMockHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdvMockReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := apimind.SaveAdvMock(r.Context(), svcCtx, &req)
		writeYapiResp(r, w, resp, err)
	}
}

func GetAdvMockCaseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdvMockCaseGetReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := apimind.GetAdvMockCase(r.Context(), svcCtx, &req)
		writeYapiResp(r, w, resp, err)
	}
}

func SaveAdvMockCaseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdvMockCaseReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := apimind.SaveAdvMockCase(r.Context(), svcCtx, &req)
		writeYapiResp(r, w, resp, err)
	}
}

func DeleteAdvMockCaseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdvMockCaseDeleteReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := apimind.DeleteAdvMockCase(r.Context(), svcCtx, &req)
		writeYapiResp(r, w, resp, err)
	}
}

func HideAdvMockCaseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AdvMockCaseHideReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := apimind.HideAdvMockCase(r.Context(), svcCtx, &req)
		writeYapiResp(r, w, resp, err)
	}
}

func writeYapiResp(r *http.Request, w http.ResponseWriter, resp *types.YapiResp, err error) {
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	httpx.OkJsonCtx(r.Context(), w, resp)
}
