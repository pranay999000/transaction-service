package http

import nethttp "net/http"

var routeRegistrations []func(*nethttp.ServeMux)

type RouteRegistrar interface {
	RegisterRoutes(mux *nethttp.ServeMux)
}

func RegisterHandler(mux *nethttp.ServeMux, pattern string, handlerFunc nethttp.HandlerFunc) {
	mux.HandleFunc(pattern, handlerFunc)
}

func Register(h any) {
	rr, ok := h.(RouteRegistrar)
	if !ok {
		panic("http.Register: handler must implement RegisterRoutes")
	}

	routeRegistrations = append(routeRegistrations, rr.RegisterRoutes)
}

func NewRouter() *nethttp.ServeMux {
	mux := nethttp.NewServeMux()

	for _, register := range routeRegistrations {
		register(mux)
	}

	routeRegistrations = nil

	return mux
}
