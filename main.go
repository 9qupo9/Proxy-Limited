package main

import (
	"log"
	"net/http"
)

const (
	listenAddr  = ":8080"
	upstreamURL = "http://localhost:8081"
	refillRate  = 2.0
	capacity    = 5.0
)

func main() {
	limiter := NewRateLimiter(refillRate, capacity)

	proxy, err := NewProxy(upstreamURL)
	if err != nil {
		log.Fatal("failed to create proxy: ", err)
	}

	handler := RateLimitMiddleware(limiter, proxy)

	log.Printf("API gateway started on %s", listenAddr)
	log.Printf("Rate limiting enabled: %.0f requests per %.0f seconds", refillRate, capacity)

	if err := http.ListenAndServe(listenAddr, handler); err != nil {
		log.Fatal("server error: ", err)
	}
}
