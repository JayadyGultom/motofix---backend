package gateway

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

type RouteConfig struct {
	PathPrefix string
	TargetURL  string
}

type Proxy struct {
	routes   []RouteConfig
	handlers map[string]http.Handler
}

func NewProxy(routes []RouteConfig) *Proxy {
	return &Proxy{
		routes:   routes,
		handlers: make(map[string]http.Handler),
	}
}

func (p *Proxy) RegisterHandler(prefix string, handler http.Handler) {
	if p.handlers == nil {
		p.handlers = make(map[string]http.Handler)
	}
	p.handlers[prefix] = handler
}

func (p *Proxy) Serve(w http.ResponseWriter, r *http.Request) {
	// 1. Check for in-process handlers (for Monolith/Railway deployment)
	for prefix, handler := range p.handlers {
		if strings.HasPrefix(r.URL.Path, prefix) {
			handler.ServeHTTP(w, r)
			return
		}
	}

	// 2. Fallback to Proxy (for Microservice deployment)
	for _, route := range p.routes {
		if strings.HasPrefix(r.URL.Path, route.PathPrefix) {
			if route.TargetURL == "" {
				continue
			}
			target, err := url.Parse(route.TargetURL)
			if err != nil {
				log.Printf("ERROR: Invalid target URL %s: %v", route.TargetURL, err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			proxy := httputil.NewSingleHostReverseProxy(target)
			proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
				log.Printf("ERROR: Proxy error for %s → %s: %v", r.URL.Path, route.TargetURL, err)
				http.Error(w, `{"success":false,"error":"Service unavailable"}`, http.StatusBadGateway)
			}

			proxy.ServeHTTP(w, r)
			return
		}
	}

	http.Error(w, `{"success":false,"error":"Route not found"}`, http.StatusNotFound)
}

func (p *Proxy) Handler() http.Handler {
	return http.HandlerFunc(p.Serve)
}
