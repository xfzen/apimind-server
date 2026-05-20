package apimind

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	wikisvc "apimind/internal/service/wiki"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetWikiDescHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WikiDescReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		data, code, msg, err := svcCtx.WikiService.Get(r.Context(), req.ProjectId)
		writeYapiResp(r, w, &types.YapiResp{Errcode: code, Errmsg: msg, Data: data}, err)
	}
}

func UpdateWikiDescHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WikiDescReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		uid, username := currentUserMeta(r, svcCtx)
		data, code, msg, err := svcCtx.WikiService.Up(r.Context(), wikisvc.UpInput{
			ProjectID: req.ProjectId,
			Desc:      req.Desc,
			Markdown:  req.Markdown,
			UID:       uid,
			Username:  username,
			Origin:    wikiRequestOrigin(r),
		})
		writeYapiResp(r, w, &types.YapiResp{Errcode: code, Errmsg: msg, Data: data}, err)
	}
}

func WikiConflictHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			http.Error(w, "websocket required", http.StatusBadRequest)
			return
		}
		conn, err := acceptWebSocket(w, r)
		if err != nil {
			return
		}
		defer conn.Close()

		projectID, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || projectID <= 0 {
			_ = writeWebSocketText(conn, []byte("id 参数有误"))
			return
		}
		uid, _ := currentUserMeta(r, svcCtx)
		defer func() {
			_ = svcCtx.WikiService.UpdateEditUID(r.Context(), projectID, 0)
		}()

		for {
			opcode, payload, err := readWebSocketMessage(conn)
			if err != nil || opcode == 8 {
				return
			}
			switch strings.TrimSpace(string(payload)) {
			case "start":
				wiki, err := svcCtx.Wikis.Get(r.Context(), projectID)
				if err == nil && wiki != nil && wiki.EditUID == uid {
					_ = svcCtx.Wikis.UpdateEditUID(r.Context(), wiki.ID, 0)
				}
			case "end":
				_ = svcCtx.WikiService.UpdateEditUID(r.Context(), projectID, 0)
			case "editor":
				resp, err := wikiConflictResponse(r, svcCtx, projectID, uid)
				if err != nil {
					_ = writeWebSocketText(conn, []byte(err.Error()))
					continue
				}
				_ = writeWebSocketJSON(conn, resp)
			}
		}
	}
}

func wikiConflictResponse(r *http.Request, svcCtx *svc.ServiceContext, projectID, uid int64) (map[string]any, error) {
	wiki, err := svcCtx.Wikis.Get(r.Context(), projectID)
	if err != nil {
		return nil, err
	}
	if wiki == nil {
		return map[string]any{"errno": 0, "data": nil}, nil
	}
	if wiki.EditUID != 0 && wiki.EditUID != uid {
		username := ""
		if user, err := svcCtx.Users.FindByID(r.Context(), wiki.EditUID); err == nil && user != nil {
			username = user.Username
		}
		return map[string]any{
			"errno": wiki.EditUID,
			"data":  map[string]any{"uid": wiki.EditUID, "username": username},
		}, nil
	}
	if err := svcCtx.Wikis.UpdateEditUID(r.Context(), wiki.ID, uid); err != nil {
		return nil, err
	}
	wiki.EditUID = uid
	return map[string]any{"errno": 0, "data": wiki}, nil
}

func currentUserMeta(r *http.Request, svcCtx *svc.ServiceContext) (int64, string) {
	if svcCtx.UserService != nil {
		if status, err := svcCtx.UserService.Status(r.Context(), r); err == nil && status.User != nil {
			return status.User.ID, status.User.Username
		}
	}
	if uid, ok := uidFromRequest(r); ok {
		if svcCtx.Users != nil {
			if user, err := svcCtx.Users.FindByID(r.Context(), uid); err == nil && user != nil {
				return uid, user.Username
			}
		}
		return uid, fmt.Sprintf("User-%d", uid)
	}
	return 999999, "admin"
}

func wikiRequestOrigin(r *http.Request) string {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		return origin
	}
	proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if proto == "" {
		proto = "http"
	}
	host := r.Host
	if forwardedHost := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); forwardedHost != "" {
		host = forwardedHost
	}
	if host == "" {
		return ""
	}
	return proto + "://" + host
}

func readWebSocketMessage(conn net.Conn) (byte, []byte, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, nil, err
	}
	opcode := header[0] & 0x0f
	masked := header[1]&0x80 != 0
	length := int64(header[1] & 0x7f)
	if length == 126 {
		buf := make([]byte, 2)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return 0, nil, err
		}
		length = int64(buf[0])<<8 | int64(buf[1])
	} else if length == 127 {
		buf := make([]byte, 8)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return 0, nil, err
		}
		length = int64(0)
		for _, b := range buf {
			length = length<<8 | int64(b)
		}
	}
	var mask []byte
	if masked {
		mask = make([]byte, 4)
		if _, err := io.ReadFull(conn, mask); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(conn, payload); err != nil {
			return 0, nil, err
		}
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	if opcode == 9 {
		_ = writeWebSocketFrame(conn, 0x8a, payload)
	}
	return opcode, payload, nil
}

func writeWebSocketFrame(conn net.Conn, firstByte byte, payload []byte) error {
	header := []byte{firstByte}
	switch l := len(payload); {
	case l < 126:
		header = append(header, byte(l))
	case l <= 65535:
		header = append(header, 126, byte(l>>8), byte(l))
	default:
		header = append(header, 127)
		for shift := 56; shift >= 0; shift -= 8 {
			header = append(header, byte(len(payload)>>shift))
		}
	}
	if _, err := conn.Write(header); err != nil {
		return err
	}
	_, err := conn.Write(payload)
	return err
}
