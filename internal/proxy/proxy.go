package proxy

import (
	"log"
	"net/http/httputil"
	"net/url"
)

func NewProxy(target string) *httputil.ReverseProxy {

	url, err := url.Parse(target)
	if err != nil {
		log.Fatal(err)
	}

	return httputil.NewSingleHostReverseProxy(url)
}
