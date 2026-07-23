package mock

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, handler http.Handler) {
	methods := []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodOptions,
		http.MethodHead,
	}
	paths := []string{
		"/mock/:project",
		"/mock/:project/:p1",
		"/mock/:project/:p1/:p2",
		"/mock/:project/:p1/:p2/:p3",
		"/mock/:project/:p1/:p2/:p3/:p4",
		"/mock/:project/:p1/:p2/:p3/:p4/:p5",
		"/mock/:project/:p1/:p2/:p3/:p4/:p5/:p6",
		"/mock/:project/:p1/:p2/:p3/:p4/:p5/:p6/:p7",
		"/mock/:project/:p1/:p2/:p3/:p4/:p5/:p6/:p7/:p8",
	}
	routes := make([]rest.Route, 0, len(methods)*len(paths))
	for _, method := range methods {
		for _, path := range paths {
			routes = append(routes, rest.Route{
				Method:  method,
				Path:    path,
				Handler: handler.ServeHTTP,
			})
		}
	}
	server.AddRoutes(routes)
}
