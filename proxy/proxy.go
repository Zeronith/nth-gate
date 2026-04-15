package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/Zeronith/api-gateway/config"
	"github.com/Zeronith/api-gateway/middleware"
	ratelimit "github.com/Zeronith/api-gateway/rate-limit"
)

func NewProxyMap(routes []config.Route) map[string]http.Handler {
	handlerMap := map[string]http.Handler{}
	for _, v := range routes {
		targetUrl, err := url.Parse(v.Target)
		if err != nil {
			log.Fatalf("Error during parsing url \n Error : %v", err)
		}
		proxy := &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				pr.SetURL(targetUrl)
				pr.SetXForwarded()
			},
		}
		var handler http.Handler = proxy
		if v.Middleware != nil {
			if v.Middleware.Auth != nil {
				if v.Middleware.Auth.Algorithm == "" {
					v.Middleware.Auth.Algorithm = "HS256"
				}
				secret := os.Getenv(v.Middleware.Auth.SecretEnv)
				if secret == "" {
					log.Fatalf("JWT secret env variable %s is not set", v.Middleware.Auth.SecretEnv)
				}
				handler = middleware.Authenticate(v.Middleware.Auth.Algorithm, secret, handler)
			}
			if v.Middleware.RateLimit != nil {
				limiter := ratelimit.NewLimiter(v.Middleware.RateLimit.Request, v.Middleware.RateLimit.DurationInMinute)
				handler = middleware.RateLimit(limiter, handler)
			}
			if v.Middleware.Logging != nil && v.Middleware.Logging.IsEnabled {
				handler = middleware.Logger(handler)
			}
		}
		handlerMap[v.Path] = handler
	}
	return handlerMap
}
