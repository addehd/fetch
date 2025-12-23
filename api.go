package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// ScrapeRequest represents the API request body
type ScrapeRequest struct {
	URL    string        `json:"url"`
	Fields []FieldConfig `json:"fields"`
	Type   string        `json:"type,omitempty"` // Optional object type (e.g. "property", "product")
}

// ScrapeResponse represents the API response
type ScrapeResponse struct {
	Success   bool          `json:"success"`
	URL       string        `json:"url"`
	Category  PageCategory  `json:"category"`
	Data      ExtractedData `json:"data,omitempty"`
	Error     string        `json:"error,omitempty"`
	Timestamp string        `json:"timestamp"`
}

// APIServer wraps the scraper functionality as an HTTP API
type APIServer struct {
	port string
}

// NewAPIServer creates a new API server
func NewAPIServer(port string) *APIServer {
	return &APIServer{port: port}
}

// Start starts the HTTP server
func (s *APIServer) Start() error {
	http.HandleFunc("/scrape", s.handleScrape)
	http.HandleFunc("/health", s.handleHealth)
	
	fmt.Printf("🚀 API server starting on http://localhost:%s\n", s.port)
	fmt.Println("\nEndpoints:")
	fmt.Println("  POST /scrape  - Scrape a URL with dynamic config")
	fmt.Println("  GET  /health  - Health check")
	fmt.Println("\nExample request:")
	fmt.Printf(`  curl -X POST http://localhost:%s/scrape \
    -H "Content-Type: application/json" \
    -d '{
      "url": "https://example.com",
      "fields": [
        {"name": "title", "selector": "h1"}
      ]
    }'
`, s.port)
	fmt.Println()
	
	return http.ListenAndServe(":"+s.port, nil)
}

// handleHealth returns server health status
func (s *APIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// handleScrape handles scraping requests
func (s *APIServer) handleScrape(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Only accept POST requests
	if r.Method != http.MethodPost {
		s.sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	
	// Parse request body
	var req ScrapeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, http.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
		return
	}
	
	// Validate request
	if req.URL == "" {
		s.sendError(w, http.StatusBadRequest, "url is required")
		return
	}
	if len(req.Fields) == 0 {
		s.sendError(w, http.StatusBadRequest, "at least one field is required")
		return
	}
	
	// Default type if not provided
	if req.Type == "" {
		req.Type = "scraped_data"
	}
	
	// Step 1: Probe
	result, err := probeURL(req.URL)
	if err != nil {
		s.sendError(w, http.StatusInternalServerError, fmt.Sprintf("probe failed: %v", err))
		return
	}
	
	// Step 2: Analyze
	category := analyzePage(result)
	result.Category = category
	
	// Step 3: Extract
	siteConfig := &SiteConfig{
		Name:       "dynamic",
		URLPattern: req.URL,
		Type:       req.Type,
		Fields:     req.Fields,
	}
	
	extractor := NewExtractor(result, siteConfig)
	data, err := extractor.Extract()
	if err != nil {
		s.sendError(w, http.StatusInternalServerError, fmt.Sprintf("extraction failed: %v", err))
		return
	}
	
	// Optional: Save to disk (can be disabled with a flag)
	if os.Getenv("SAVE_TO_DISK") == "true" {
		if err := saveToDataDir(data, req.URL, req.Type); err != nil {
			log.Printf("Warning: Failed to save to data directory: %v", err)
		}
	}
	
	// Send success response
	response := ScrapeResponse{
		Success:   true,
		URL:       req.URL,
		Category:  category,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// sendError sends an error response
func (s *APIServer) sendError(w http.ResponseWriter, statusCode int, message string) {
	response := ScrapeResponse{
		Success:   false,
		Error:     message,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
