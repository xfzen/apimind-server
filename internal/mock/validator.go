package mock

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"apimind/internal/domain"
	"apimind/pkg/yapi/mockschema"
)

type requestData struct {
	Query       map[string]string
	Body        any
	Raw         []byte
	HTTPRequest *http.Request
}

type RequestData = requestData

func readRequestData(r *http.Request) (requestData, error) {
	out := requestData{Query: map[string]string{}, HTTPRequest: r}
	for k, values := range r.URL.Query() {
		if len(values) > 0 {
			out.Query[k] = values[0]
		}
	}
	if r.Body == nil {
		return out, nil
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return out, err
	}
	out.Raw = raw
	if len(raw) == 0 {
		return out, nil
	}
	if strings.Contains(r.Header.Get("Content-Type"), "json") {
		var body any
		if err := json.Unmarshal(raw, &body); err == nil {
			out.Body = body
			return out, nil
		}
	}
	out.Body = string(raw)
	return out, nil
}

func validateStrict(iface domain.Interface, req requestData) (bool, string) {
	missing := make([]string, 0)
	for _, item := range iface.ReqQuery {
		if isRequired(item.Required) && req.Query[item.Name] == "" {
			missing = append(missing, item.Name)
		}
	}
	if len(missing) > 0 {
		return false, fmt.Sprintf("错误信息：缺少必须字段 %s  ", strings.Join(missing, ","))
	}
	if iface.ReqBodyType == "json" && iface.ReqBodyIsJSONSchema && strings.TrimSpace(iface.ReqBodyOther) != "" {
		body := req.Body
		if body == nil && len(req.Raw) > 0 {
			var parsed any
			if err := json.Unmarshal(req.Raw, &parsed); err == nil {
				body = parsed
			}
		}
		if err := mockschema.ValidateDraft04([]byte(iface.ReqBodyOther), body); err != nil {
			return false, "错误信息：schema 验证请求参数 " + err.Error()
		}
	}
	return true, ""
}

func isRequired(v string) bool {
	return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "required")
}
