package main

import (
	"net/http"
	"strconv"

	"github.com/Zeronith/api-gateway/config"
	"github.com/Zeronith/api-gateway/proxy"
	"github.com/Zeronith/api-gateway/router"
)

func main() {
	config := config.NewConfig("./config.yml")
	proxyMap := proxy.NewProxyMap(config.Routes)
	router := router.NewRouter(proxyMap)

	http.ListenAndServe(":"+strconv.Itoa(config.Server.Port), router)
}
