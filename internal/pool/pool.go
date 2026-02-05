package pool

import (
	"log"
	"net"
	"sync/atomic"
	"time"

	"github.com/BiChong-Jin/load-balancer-GO/internal/server"
)

type ServerPool struct {
	backends []*server.Backend
	current  uint64
}

func (s *ServerPool) AddBackend(backend *server.Backend) {
	s.backends = append(s.backends, backend)
}

func (s *ServerPool) GetNextValidPeer() *server.Backend {
	total := len(s.backends)
	if total == 0 {
		return nil
	}

	next := atomic.AddUint64(&s.current, 1)

	for i := 0; i < total; i++ {
		idx := (int(next) + i) % total
		if s.backends[idx].IsAlive() {
			return s.backends[idx]
		}
	}
	return nil
}

func (s *ServerPool) MarkBackendStatus(backendURL string, alive bool) {
	total := len(s.backends)

	for i := 0; i < total; i++ {
		if backendURL == s.backends[i].URL.String() {
			s.backends[i].SetAlive(alive)
		}
	}
}

func (s *ServerPool) HealthCheck() {
	for _, backend := range s.backends {
		addr := backend.URL.Host

		conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
		if err != nil {
			backend.SetAlive(false)
			log.Printf("Backend %s is down: %v", addr, err)
		} else {
			backend.SetAlive(true)
			conn.Close()
		}
	}
}
