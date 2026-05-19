package apimind

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func testQueryEcho(w http.ResponseWriter, r *http.Request) {
	httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: queryMap(r)})
}

func testBodyEcho(w http.ResponseWriter, r *http.Request) {
	data, err := parseTestBody(r)
	if err != nil {
		httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 402, Errmsg: err.Error(), Data: nil})
		return
	}
	httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: data})
}

func testUploadEcho(w http.ResponseWriter, r *http.Request) {
	httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: map[string]string{"res": "上传成功"}})
}

func testHttpCodeEcho(w http.ResponseWriter, r *http.Request) {
	code := http.StatusOK
	if raw := r.URL.Query().Get("code"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 100 && parsed <= 999 {
			code = parsed
		}
	}
	data, err := parseTestBody(r)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(types.YapiResp{Errcode: 402, Errmsg: err.Error(), Data: nil})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: data})
}

func testRawEcho(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 402, Errmsg: err.Error(), Data: nil})
		return
	}
	httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: string(body)})
}

func testResponse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text")
	_ = json.NewEncoder(w).Encode(map[string]string{"b": "12", "c": "23"})
}

func parseTestBody(r *http.Request) (any, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return map[string]any{}, nil
	}
	var data any
	if err := json.Unmarshal(body, &data); err == nil {
		return data, nil
	}
	if strings.Contains(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		values, err := url.ParseQuery(string(body))
		if err == nil {
			return valuesMap(values), nil
		}
	}
	return string(body), nil
}

func queryMap(r *http.Request) map[string]any {
	out := make(map[string]any, len(r.URL.Query()))
	for key, values := range r.URL.Query() {
		if len(values) == 1 {
			out[key] = values[0]
		} else {
			copied := make([]string, len(values))
			copy(copied, values)
			out[key] = copied
		}
	}
	return out
}

func valuesMap(values url.Values) map[string]any {
	out := make(map[string]any, len(values))
	for key, items := range values {
		if len(items) == 1 {
			out[key] = items[0]
		} else {
			copied := make([]string, len(items))
			copy(copied, items)
			out[key] = copied
		}
	}
	return out
}
