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
	routes []RouteConfig
}

func NewProxy(routes []RouteConfig) *Proxy {
	return &Proxy{routes: routes}
}

func (p *Proxy) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, route := range p.routes {
			if strings.HasPrefix(r.URL.Path, route.PathPrefix) {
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
	})
}
