package balancer

import (
	"github.com/BiChong-Jin/load-balancer-GO/internal/pool"
	"net/http"
)

type LoadBalancer struct {
	Pool *pool.ServerPool
}

func NewLoadBalancer(p *pool.ServerPool) *LoadBalancer {
	return &LoadBalancer{Pool: p}
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	bk := lb.Pool.GetNextValidPeer()
	if bk == nil {
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}

	bk.ReverseProxy.ServeHTTP(w, r)
}
