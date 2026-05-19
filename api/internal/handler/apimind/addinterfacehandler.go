package apimind

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 新增接口
func AddInterfaceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := parseAddInterfaceReq(r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewAddInterfaceLogic(r.Context(), svcCtx)
		resp, err := l.AddInterface(req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func parseAddInterfaceReq(r *http.Request) (*types.InterfaceCreateReq, error) {
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		var raw struct {
			ProjectId           int64                         `json:"projectId"`
			ProjectIdLegacy     any                           `json:"project_id"`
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
		projectID := raw.ProjectId
		if projectID == 0 {
			projectID = parseHandlerInt64(raw.ProjectIdLegacy)
		}
		return &types.InterfaceCreateReq{
			ProjectId:           projectID,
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

	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	return &types.InterfaceCreateReq{
		ProjectId:       parseHandlerInt64(firstFormValue(r, "projectId")),
		ProjectIdLegacy: firstFormValue(r, "project_id"),
		Title:           firstFormValue(r, "title"),
		Path:            firstFormValue(r, "path"),
		Method:          firstFormValue(r, "method"),
		Catid:           firstFormValue(r, "catid"),
		Desc:            firstFormValue(r, "desc"),
		ReqBody:         firstFormValue(r, "reqBody"),
		ReqBodyOther:    firstFormValue(r, "req_body_other"),
		ResBody:         firstFormValue(r, "resBody"),
		ResBodyLegacy:   firstFormValue(r, "res_body"),
	}, nil
}

func firstFormValue(r *http.Request, key string) string {
	values := r.Form[key]
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func parseHandlerInt64(value any) int64 {
	switch v := value.(type) {
	case nil:
		return 0
	case int64:
		return v
	case float64:
		return int64(v)
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return 0
		}
		parsed, _ := strconv.ParseInt(v, 10, 64)
		return parsed
	default:
		parsed, _ := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		return parsed
	}
}
