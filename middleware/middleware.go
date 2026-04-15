package middleware

import (
	"log"
	"net"
	"net/http"

	ratelimit "github.com/Zeronith/api-gateway/rate-limit"
)

func RateLimit(limiter *ratelimit.Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		isAllowed := limiter.Allow(ip)
		if !isAllowed {
			http.Error(w, "Too many request ", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Print(r.RemoteAddr, " ", r.Method)
		next.ServeHTTP(w, r)
	})
}
