package router

import (
	"net/http"
	"net/http/httputil"
	"strings"
)

func NewRouter(proxyMap map[string]*httputil.ReverseProxy) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fullPath := r.URL.Path
		firstPath := strings.Split(fullPath, "/")
		proxy, ok := proxyMap["/"+firstPath[1]]
		if !ok {
			http.NotFound(w, r)
			return
		}
		proxy.ServeHTTP(w, r)
	}
}
