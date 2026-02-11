package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"api-gateway/config"
)

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next(lrw, r)
		duration := time.Since(start)
		log.Printf("[%s] %s %s - %d - %v", r.RemoteAddr, r.Method, r.URL.Path, lrw.statusCode, duration)
	}
}

func main() {
	configPath := flag.String("config", "config/config.yaml", "Path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	proxies := make(map[string]*httputil.ReverseProxy)

	for _, svc := range cfg.Services {
		serviceURL, err := url.Parse(svc.URL)
		if err != nil {
			log.Fatalf("Failed to parse URL for %s: %v", svc.Name, err)
		}
		proxies[svc.Name] = httputil.NewSingleHostReverseProxy(serviceURL)

		path := svc.Path
		name := svc.Name
		proxy := proxies[svc.Name]

		http.HandleFunc(path, loggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("[%s] Incoming request: %s %s", r.RemoteAddr, r.Method, r.URL.Path)
			log.Printf("[%s] Proxying to %s: %s %s", r.RemoteAddr, name, r.Method, r.URL.Path)
			proxy.ServeHTTP(w, r)
		}))

		log.Printf("%s available at: http://localhost:%d%s", name, cfg.Gateway.Port, path)
	}

	http.HandleFunc("/health", loggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Health check: %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))

	addr := fmt.Sprintf(":%d", cfg.Gateway.Port)
	log.Printf("API Gateway running on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
