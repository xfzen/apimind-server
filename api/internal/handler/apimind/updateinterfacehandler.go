package apimind

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 更新接口
func UpdateInterfaceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := parseUpdateInterfaceReq(r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewUpdateInterfaceLogic(r.Context(), svcCtx)
		resp, err := l.UpdateInterface(req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func parseUpdateInterfaceReq(r *http.Request) (*types.InterfaceUpdateReq, error) {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		var raw struct {
			Id                  any                           `json:"id"`
			Title               string                        `json:"title"`
			Path                string                        `json:"path"`
			Method              string                        `json:"method"`
			Catid               any                           `json:"catid"`
			Desc                string                        `json:"desc"`
			ReqBody             string                        `json:"reqBody"`
			ReqBodyOther        string                        `json:"req_body_other"`
			ResBody             string                        `json:"resBody"`
			ResBodyLegacy       string                        `json:"res_body"`
			ReqQuery            []types.InterfaceSaveKeyValue `json:"req_query"`
			ReqHeaders          []types.InterfaceSaveKeyValue `json:"req_headers"`
			ReqParams           []types.InterfaceSaveParam    `json:"req_params"`
			ReqBodyType         string                        `json:"req_body_type"`
			ReqBodyForm         []types.InterfaceSaveKeyValue `json:"req_body_form"`
			ReqBodyIsJSONSchema bool                          `json:"req_body_is_json_schema"`
			ResBodyType         string                        `json:"res_body_type"`
			ResBodyIsJSONSchema bool                          `json:"res_body_is_json_schema"`
			Markdown            string                        `json:"markdown"`
			Status              string                        `json:"status"`
			APIOpened           bool                          `json:"api_opened"`
			CustomFieldValue    string                        `json:"custom_field_value"`
			Tag                 []string                      `json:"tag"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, err
		}
		return &types.InterfaceUpdateReq{
			Raw:                 string(body),
			Id:                  parseHandlerInt64(raw.Id),
			Title:               raw.Title,
			Path:                raw.Path,
			Method:              raw.Method,
			Catid:               strconv.FormatInt(parseHandlerInt64(raw.Catid), 10),
			Desc:                raw.Desc,
			ReqBody:             raw.ReqBody,
			ReqQuery:            raw.ReqQuery,
			ReqHeaders:          raw.ReqHeaders,
			ReqParams:           raw.ReqParams,
			ReqBodyType:         raw.ReqBodyType,
			ReqBodyIsJsonSchema: raw.ReqBodyIsJSONSchema,
			ReqBodyForm:         raw.ReqBodyForm,
			ReqBodyOther:        raw.ReqBodyOther,
			ResBody:             raw.ResBody,
			ResBodyLegacy:       raw.ResBodyLegacy,
			ResBodyType:         raw.ResBodyType,
			ResBodyIsJsonSchema: raw.ResBodyIsJSONSchema,
			Markdown:            raw.Markdown,
			Status:              raw.Status,
			ApiOpened:           raw.APIOpened,
			CustomFieldValue:    raw.CustomFieldValue,
			Tag:                 raw.Tag,
		}, nil
	}

	var req types.InterfaceUpdateReq
	if err := httpx.Parse(r, &req); err != nil {
		return nil, err
	}
	return &req, nil
}
