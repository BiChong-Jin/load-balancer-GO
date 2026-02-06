package health

import (
	"github.com/BiChong-Jin/load-balancer-GO/internal/pool"
	"time"
)

type Checker struct {
	Pool     *pool.ServerPool
	Interval time.Duration
}

func NewChecker(pool *pool.ServerPool, interval time.Duration) *Checker {
	return &Checker{
		Pool:     pool,
		Interval: interval,
	}
}

func (c *Checker) Start() {
	ticker := time.NewTicker(c.Interval)

	go func() {
		for {
			select {
			case <-ticker.C:
				c.Pool.HealthCheck()
			}
		}
	}()
}
