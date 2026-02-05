package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

func NewReverseProxy(target *url.URL) *httputil.ReverseProxy {
  rp := httputil.NewSingleHostReverseProxy(target)
  
  originalDirector := rp.Director

  rp.Director = func(r *http.Request) {
    originalDirector(r)
    r.Host = target.Host
  }

  return rp

}
