package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logger(enabled bool, next http.Handler) http.Handler {
	if !enabled {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{
			ResponseWriter: w,
			status:         200,
		}

		next.ServeHTTP(rec, r)

		log.Printf(
			"%s %s %d %s %s %s",
			r.Method,
			r.URL.Path,
			rec.status,
			time.Since(start),
			r.RemoteAddr,
			r.UserAgent(),
		)
	})
}

func addCORS(resp *http.Response) error {
	resp.Header.Set("Access-Control-Allow-Origin", "*")
	resp.Header.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	resp.Header.Set("Access-Control-Allow-Headers", "*")
	return nil
}

func getClientIP(req *http.Request) string {
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}
	if req.RemoteAddr != "" {
		if idx := strings.LastIndex(req.RemoteAddr, ":"); idx != -1 {
			return req.RemoteAddr[:idx]
		}
		return req.RemoteAddr
	}
	return ""
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT environment variable is required")
	}

	logging := strings.ToLower(os.Getenv("LOGGING")) == "true"

	assetsURL, err := url.Parse("https://us-assets.i.posthog.com")
	if err != nil {
		log.Fatal(err)
	}

	apiURL, err := url.Parse("https://us.i.posthog.com")
	if err != nil {
		log.Fatal(err)
	}

	assetsProxy := httputil.NewSingleHostReverseProxy(assetsURL)
	apiProxy := httputil.NewSingleHostReverseProxy(apiURL)

	assetsProxy.Director = func(req *http.Request) {
		clientIP := getClientIP(req)
		req.URL.Scheme = assetsURL.Scheme
		req.URL.Host = assetsURL.Host
		req.Host = assetsURL.Host
		if clientIP != "" {
			req.Header.Set("X-Forwarded-For", clientIP)
		}
	}

	apiProxy.Director = func(req *http.Request) {
		clientIP := getClientIP(req)
		req.URL.Scheme = apiURL.Scheme
		req.URL.Host = apiURL.Host
		req.Host = apiURL.Host
		if clientIP != "" {
			req.Header.Set("X-Forwarded-For", clientIP)
		}
	}

	assetsProxy.ModifyResponse = addCORS
	apiProxy.ModifyResponse = addCORS

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/static/") {
			assetsProxy.ServeHTTP(w, r)
			return
		}

		apiProxy.ServeHTTP(w, r)
	})

	log.Printf("PostHog proxy listening on :%s (logging=%v)\n", port, logging)
	log.Fatal(http.ListenAndServe(":"+port, logger(logging, mux)))
}
