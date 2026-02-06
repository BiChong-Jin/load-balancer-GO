package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/BiChong-Jin/load-balancer-GO/internal/balancer"
	"github.com/BiChong-Jin/load-balancer-GO/internal/config"
	"github.com/BiChong-Jin/load-balancer-GO/internal/health"
	"github.com/BiChong-Jin/load-balancer-GO/internal/pool"
	"github.com/BiChong-Jin/load-balancer-GO/internal/proxy"
	"github.com/BiChong-Jin/load-balancer-GO/internal/server"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Load config successfully.")

	serverPool := &pool.ServerPool{}

	for _, backendURL := range cfg.Backends {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Fatal(err)
		}

		rp := proxy.NewReverseProxy(parsedURL)

		backend := &server.Backend{
			URL:          parsedURL,
			Alive:        true,
			ReverseProxy: rp,
		}

		serverPool.AddBackend(backend)
		fmt.Printf("Added backend: %s\n", backendURL)
	}

	interval := time.Duration(cfg.HealthCheckInterval) * time.Second
	checker := health.NewChecker(serverPool, interval)
	checker.Start()
	fmt.Printf("Health checker started.\n")

	lb := balancer.NewLoadBalancer(serverPool)
	addr := fmt.Sprintf(":%d", cfg.Port)
	fmt.Printf("Load Balancer listening on %s\n", addr)
	err = http.ListenAndServe(addr, lb)
	if err != nil {
		log.Fatal(err)
	}
}
