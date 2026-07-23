package apimind

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/internal/domain"
)

const websocketMagicGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func SolveConflictHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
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

		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			_ = writeWebSocketText(conn, []byte("id 参数有误"))
			return
		}
		iface, err := svcCtx.Interfaces.Get(r.Context(), id)
		if err != nil {
			_ = writeWebSocketText(conn, []byte(err.Error()))
			return
		}
		if iface == nil {
			_ = writeWebSocketJSON(conn, map[string]any{"errno": 0, "data": nil})
			return
		}
		uid := int64(0)
		if status, err := svcCtx.UserService.Status(r.Context(), r); err == nil && status.User != nil {
			uid = status.User.ID
		} else if cookieUID, ok := uidFromRequest(r); ok {
			uid = cookieUID
		}
		if iface.EditUID != 0 && iface.EditUID != uid {
			username := ""
			if user, err := svcCtx.Users.FindByID(r.Context(), iface.EditUID); err == nil && user != nil {
				username = user.Username
			}
			_ = writeWebSocketJSON(conn, map[string]any{
				"errno": iface.EditUID,
				"data":  map[string]any{"uid": iface.EditUID, "username": username},
			})
		} else {
			_ = svcCtx.Interfaces.UpdateEditUID(r.Context(), id, uid)
			_ = writeWebSocketJSON(conn, map[string]any{
				"errno": 0,
				"data":  interfaceConflictDetail(iface),
			})
		}
		readUntilWebSocketClose(conn)
		_ = svcCtx.Interfaces.UpdateEditUID(r.Context(), id, 0)
	}
}

func interfaceConflictDetail(iface *domain.Interface) map[string]any {
	if iface == nil {
		return nil
	}
	tags := iface.Tag
	if tags == nil {
		tags = []string{}
	}
	reqQuery := iface.ReqQuery
	if reqQuery == nil {
		reqQuery = []domain.InterfaceKeyValue{}
	}
	reqHeaders := iface.ReqHeaders
	if reqHeaders == nil {
		reqHeaders = []domain.InterfaceKeyValue{}
	}
	reqParams := iface.ReqParams
	if reqParams == nil {
		reqParams = []domain.InterfaceSimpleParam{}
	}
	reqBodyForm := iface.ReqBodyForm
	if reqBodyForm == nil {
		reqBodyForm = []domain.InterfaceKeyValue{}
	}
	return map[string]any{
		"_id":                     iface.ID,
		"title":                   iface.Title,
		"uid":                     iface.UID,
		"path":                    iface.Path,
		"method":                  iface.Method,
		"project_id":              iface.ProjectID,
		"catid":                   iface.CatID,
		"edit_uid":                iface.EditUID,
		"status":                  iface.Status,
		"desc":                    iface.Desc,
		"markdown":                iface.Markdown,
		"add_time":                iface.AddTime,
		"up_time":                 iface.UpTime,
		"type":                    iface.Type,
		"query_path":              iface.QueryPath,
		"req_query":               reqQuery,
		"req_headers":             reqHeaders,
		"req_params":              reqParams,
		"req_body_type":           iface.ReqBodyType,
		"req_body_form":           reqBodyForm,
		"req_body_other":          iface.ReqBodyOther,
		"req_body":                iface.ReqBodyOther,
		"req_body_is_json_schema": iface.ReqBodyIsJSONSchema,
		"res_body_type":           iface.ResBodyType,
		"res_body":                iface.ResBody,
		"res_body_is_json_schema": iface.ResBodyIsJSONSchema,
		"custom_field_value":      iface.CustomFieldValue,
		"field2":                  iface.Field2,
		"field3":                  iface.Field3,
		"api_opened":              iface.APIOpened,
		"index":                   iface.Index,
		"tag":                     tags,
	}
}

func acceptWebSocket(w http.ResponseWriter, r *http.Request) (net.Conn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		http.Error(w, "missing websocket key", http.StatusBadRequest)
		return nil, http.ErrAbortHandler
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "websocket unsupported", http.StatusInternalServerError)
		return nil, http.ErrAbortHandler
	}
	sum := sha1.Sum([]byte(key + websocketMagicGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}
	_, _ = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept)
	_ = rw.Flush()
	return conn, nil
}

func writeWebSocketJSON(conn net.Conn, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return writeWebSocketText(conn, data)
}

func writeWebSocketText(conn net.Conn, payload []byte) error {
	header := []byte{0x81}
	switch l := len(payload); {
	case l < 126:
		header = append(header, byte(l))
	case l <= 65535:
		header = append(header, 126, byte(l>>8), byte(l))
	default:
		header = append(header, 127)
		buf := make([]byte, 8)
		binary.BigEndian.PutUint64(buf, uint64(l))
		header = append(header, buf...)
	}
	if _, err := conn.Write(header); err != nil {
		return err
	}
	_, err := conn.Write(payload)
	return err
}

func readUntilWebSocketClose(conn net.Conn) {
	_ = conn.SetReadDeadline(time.Now().Add(24 * time.Hour))
	for {
		header := make([]byte, 2)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		opcode := header[0] & 0x0f
		masked := header[1]&0x80 != 0
		length := int64(header[1] & 0x7f)
		if length == 126 {
			buf := make([]byte, 2)
			if _, err := io.ReadFull(conn, buf); err != nil {
				return
			}
			length = int64(binary.BigEndian.Uint16(buf))
		} else if length == 127 {
			buf := make([]byte, 8)
			if _, err := io.ReadFull(conn, buf); err != nil {
				return
			}
			length = int64(binary.BigEndian.Uint64(buf))
		}
		if masked {
			mask := make([]byte, 4)
			if _, err := io.ReadFull(conn, mask); err != nil {
				return
			}
		}
		if length > 0 {
			if _, err := io.CopyN(io.Discard, conn, length); err != nil {
				return
			}
		}
		if opcode == 8 {
			return
		}
	}
}
