package apimind

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func parseInterfaceReorderRequest(r *http.Request, req *types.ReorderReq) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "[") {
		req.Data = trimmed
		return nil
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return httpx.Parse(r, req)
}

func parseColReorderRequest(r *http.Request, req *types.ColReorderReq) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "[") {
		req.Data = trimmed
		return nil
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return httpx.Parse(r, req)
}
