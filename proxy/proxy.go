package proxy

import (
	"log"
	"net/http/httputil"
	"net/url"

	"github.com/Zeronith/api-gateway/config"
)

func NewProxyMap(routes []config.Route) map[string]*httputil.ReverseProxy {
	proxyMap := map[string]*httputil.ReverseProxy{}
	for _, v := range routes {
		targetUrl, err := url.Parse(v.Target)
		if err != nil {
			log.Fatalf("Error during parsing url \n Error : %v", err)
		}
		proxyMap[v.Path] = &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				pr.SetURL(targetUrl)
				pr.SetXForwarded()
			},
		}
	}
	return proxyMap
}
