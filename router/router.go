package router

import (
	"net/http"
	"strings"
)

func NewRouter(proxyMap map[string]http.Handler) http.HandlerFunc {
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
