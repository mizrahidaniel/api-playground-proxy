package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

type Config struct {
	AllowedDomains []string
	RateLimit      int
	Port           int
	TimeoutSeconds int
}

type ProxyRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

type ProxyResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	Timing  string            `json:"timing"`
}

var (
	config  Config
	limiter *rate.Limiter
	blockedHeaders = []string{
		"cookie", "set-cookie", "x-forwarded-for",
		"x-real-ip", "cf-connecting-ip",
	}
)

func main() {
	// Parse flags
	allowedDomainsFlag := flag.String("allowed-domains", "", "Comma-separated list of allowed domains")
	port := flag.Int("port", 8080, "Port to listen on")
	rateLimit := flag.Int("rate-limit", 100, "Requests per hour per IP")
	timeout := flag.Int("timeout", 30, "Request timeout in seconds")
	flag.Parse()

	// Configure
	config = Config{
		AllowedDomains: strings.Split(*allowedDomainsFlag, ","),
		RateLimit:      *rateLimit,
		Port:           *port,
		TimeoutSeconds: *timeout,
	}

	// Rate limiter (global for now, TODO: per-IP)
	limiter = rate.NewLimiter(rate.Limit(config.RateLimit)/3600, 10)

	// Routes
	http.HandleFunc("/execute", executeHandler)
	http.HandleFunc("/health", healthHandler)

	// Start server
	addr := fmt.Sprintf(":%d", config.Port)
	log.Printf("🚀 API Playground Proxy listening on %s", addr)
	log.Printf("📋 Allowed domains: %v", config.AllowedDomains)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func executeHandler(w http.ResponseWriter, r *http.Request) {
	// CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Rate limiting
	if !limiter.Allow() {
		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		return
	}

	// Parse request
	var proxyReq ProxyRequest
	if err := json.NewDecoder(r.Body).Decode(&proxyReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate domain
	if !isAllowedDomain(proxyReq.URL) {
		http.Error(w, "Domain not allowed", http.StatusForbidden)
		return
	}

	// Execute proxied request
	start := time.Now()
	resp, err := executeProxiedRequest(proxyReq)
	if err != nil {
		log.Printf("❌ Proxy error: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	resp.Timing = fmt.Sprintf("%dms", time.Since(start).Milliseconds())

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func executeProxiedRequest(proxyReq ProxyRequest) (*ProxyResponse, error) {
	// Build HTTP request
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.TimeoutSeconds)*time.Second)
	defer cancel()

	var bodyReader io.Reader
	if proxyReq.Body != "" {
		bodyReader = strings.NewReader(proxyReq.Body)
	}

	req, err := http.NewRequestWithContext(ctx, proxyReq.Method, proxyReq.URL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers (sanitized)
	for k, v := range proxyReq.Headers {
		if !isBlockedHeader(k) {
			req.Header.Set(k, v)
		}
	}

	// Execute request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Build response
	headers := make(map[string]string)
	for k := range resp.Header {
		headers[k] = resp.Header.Get(k)
	}

	return &ProxyResponse{
		Status:  resp.StatusCode,
		Headers: headers,
		Body:    string(body),
	}, nil
}

func isAllowedDomain(url string) bool {
	if len(config.AllowedDomains) == 0 || config.AllowedDomains[0] == "" {
		return true // No restrictions if not configured
	}

	for _, domain := range config.AllowedDomains {
		if strings.Contains(url, domain) {
			return true
		}
	}
	return false
}

func isBlockedHeader(header string) bool {
	lowerHeader := strings.ToLower(header)
	for _, blocked := range blockedHeaders {
		if lowerHeader == blocked {
			return true
		}
	}
	return false
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}
