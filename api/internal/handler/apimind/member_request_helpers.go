package apimind

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func parseAddProjectMemberReq(r *http.Request) (types.MemberOpReq, error) {
	var req types.MemberOpReq
	if !isJSONRequest(r) {
		err := httpx.Parse(r, &req)
		return req, err
	}
	payload, err := parseMemberPayload(r)
	if err != nil {
		return req, err
	}
	req.Id = payload.int64Field("id")
	req.MemberUid = payload.int64Field("member_uid")
	req.MemberUids = payload.stringListField("member_uids")
	req.UserId = payload.int64Field("userId")
	req.Role = payload.stringField("role")
	req.Notice = payload.boolField("notice")
	return req, nil
}

func parseAddGroupMemberReq(r *http.Request) (types.GroupMemberReq, error) {
	var req types.GroupMemberReq
	if !isJSONRequest(r) {
		err := httpx.Parse(r, &req)
		return req, err
	}
	payload, err := parseMemberPayload(r)
	if err != nil {
		return req, err
	}
	req.Id = payload.int64Field("id")
	req.MemberUid = payload.int64Field("member_uid")
	req.MemberUids = payload.stringListField("member_uids")
	req.GroupId = payload.int64Field("groupId")
	req.UserId = payload.int64Field("userId")
	req.Role = payload.stringField("role")
	return req, nil
}

type memberPayload map[string]any

func parseMemberPayload(r *http.Request) (memberPayload, error) {
	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber()
	var payload memberPayload
	if err := decoder.Decode(&payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func isJSONRequest(r *http.Request) bool {
	return strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json")
}

func (p memberPayload) int64Field(name string) int64 {
	return payloadInt64(p[name])
}

func (p memberPayload) stringField(name string) string {
	value, _ := p[name].(string)
	return value
}

func (p memberPayload) boolField(name string) bool {
	value, _ := p[name].(bool)
	return value
}

func (p memberPayload) stringListField(name string) []string {
	value := p[name]
	switch v := value.(type) {
	case nil:
		return nil
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			text := payloadString(item)
			if text != "" {
				out = append(out, text)
			}
		}
		return out
	default:
		text := payloadString(v)
		if text == "" {
			return nil
		}
		return []string{text}
	}
}

func payloadString(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return strings.TrimSpace(v.String())
	case float64:
		return strconv.FormatInt(int64(v), 10)
	case float32:
		return strconv.FormatInt(int64(v), 10)
	case int:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return ""
	}
}

func payloadInt64(value any) int64 {
	text := payloadString(value)
	if text == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}
