package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// requestInfo is the payload returned to the client describing their request.
type requestInfo struct {
	ClientIP     string              `json:"clientIP"`
	RemoteAddr   string              `json:"remoteAddr"`
	ForwardedFor string              `json:"forwardedFor,omitempty"`
	Method       string              `json:"method"`
	Path         string              `json:"path"`
	Protocol     string              `json:"protocol"`
	Host         string              `json:"host"`
	Scheme       string              `json:"scheme"`
	UserAgent    string              `json:"userAgent"`
	Language     string              `json:"language,omitempty"`
	Referer      string              `json:"referer,omitempty"`
	TLS          bool                `json:"tls"`
	Headers      map[string][]string `json:"headers"`
	Timestamp    string              `json:"timestamp"`
}

// clientIP extracts the best-guess client IP, honouring reverse-proxy headers
// set by nginx (X-Forwarded-For / X-Real-IP) before falling back to RemoteAddr.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// The left-most entry is the original client.
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func scheme(r *http.Request) string {
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return strings.TrimSpace(strings.Split(proto, ",")[0])
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func handleRequestInfo(w http.ResponseWriter, r *http.Request) {
	headers := make(map[string][]string, len(r.Header))
	keys := make([]string, 0, len(r.Header))
	for k, v := range r.Header {
		headers[k] = v
		keys = append(keys, k)
	}
	sort.Strings(keys)

	info := requestInfo{
		ClientIP:     clientIP(r),
		RemoteAddr:   r.RemoteAddr,
		ForwardedFor: r.Header.Get("X-Forwarded-For"),
		Method:       r.Method,
		Path:         r.URL.Path,
		Protocol:     r.Proto,
		Host:         r.Host,
		Scheme:       scheme(r),
		UserAgent:    r.UserAgent(),
		Language:     r.Header.Get("Accept-Language"),
		Referer:      r.Referer(),
		TLS:          r.TLS != nil,
		Headers:      headers,
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(info); err != nil {
		log.Printf("encode error: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/request-info", handleRequestInfo)
	mux.HandleFunc("/api/health", handleHealth)

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("ip-echo server listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
