package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// ProbeResult contains the analysis of a webpage
type ProbeResult struct {
	URL              string
	StatusCode       int
	ContentLength    int64
	HasOGTags        bool
	OGTitle          string
	OGDescription    string
	HasNextData      bool
	HasInitialState  bool
	HasRootDiv       bool
	RawHTML          string
	Category         PageCategory
}

// PageCategory determines how to scrape the page
type PageCategory string

const (
	CategoryStatic      PageCategory = "static"       // Data in HTML
	CategoryHydrated    PageCategory = "hydrated"     // JSON in script tags
	CategoryHeavyJS     PageCategory = "heavy_js"     // Needs browser
	CategoryUnknown     PageCategory = "unknown"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: go run main.go <url> <config.json>")
	}

	url := os.Args[1]
	configPath := os.Args[2]

	// Load config
	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Step 1: Probe
	fmt.Println("Step 1: Probing URL...")
	result, err := probeURL(url)
	if err != nil {
		log.Fatalf("Probe failed: %v", err)
	}

	// Step 2: Analyze
	fmt.Println("\nStep 2: Analyzing page structure...")
	category := analyzePage(result)
	result.Category = category

	// Print probe results
	printProbeResult(result)

	// Step 3: Extract
	fmt.Println("\nStep 3: Extracting data...")
	extractor := NewExtractor(result, config)
	data, err := extractor.Extract()
	if err != nil {
		log.Fatalf("Extraction failed: %v", err)
	}

	// Output extracted data
	printExtractedData(data)

	// Save to /data directory
	if err := saveToDataDir(data, url); err != nil {
		log.Printf("Warning: Failed to save to data directory: %v", err)
	} else {
		fmt.Println("\n✓ Data saved to /data directory")
	}
}

// probeURL performs a lightweight HTTP request and analysis
func probeURL(url string) (*ProbeResult, error) {
	// Create HTTP client with custom user agent
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	result := &ProbeResult{
		URL:           url,
		StatusCode:    resp.StatusCode,
		ContentLength: int64(len(body)),
		RawHTML:       string(body),
	}

	// Parse HTML
	doc, err := html.Parse(strings.NewReader(result.RawHTML))
	if err != nil {
		return result, nil // Return partial result
	}

	// Analyze HTML structure
	analyzeHTML(doc, result)

	return result, nil
}

// analyzeHTML walks the HTML tree and extracts key information
func analyzeHTML(n *html.Node, result *ProbeResult) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "meta":
			checkMetaTags(n, result)
		case "script":
			checkScriptTags(n, result)
		case "div":
			checkDivTags(n, result)
		}
	}

	// Recursively check children
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		analyzeHTML(c, result)
	}
}

// checkMetaTags extracts OpenGraph meta tags
func checkMetaTags(n *html.Node, result *ProbeResult) {
	var property, content string
	for _, attr := range n.Attr {
		if attr.Key == "property" {
			property = attr.Val
		}
		if attr.Key == "content" {
			content = attr.Val
		}
	}

	if strings.HasPrefix(property, "og:") {
		result.HasOGTags = true
		if property == "og:title" {
			result.OGTitle = content
		}
		if property == "og:description" {
			result.OGDescription = content
		}
	}
}

// checkScriptTags looks for embedded JSON data
func checkScriptTags(n *html.Node, result *ProbeResult) {
	for _, attr := range n.Attr {
		if attr.Key == "id" && attr.Val == "__NEXT_DATA__" {
			result.HasNextData = true
			return
		}
	}

	// Check script content for common patterns
	if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
		content := n.FirstChild.Data
		if strings.Contains(content, "window.__INITIAL_STATE__") {
			result.HasInitialState = true
		}
	}
}

// checkDivTags looks for typical SPA root divs
func checkDivTags(n *html.Node, result *ProbeResult) {
	for _, attr := range n.Attr {
		if attr.Key == "id" && (attr.Val == "root" || attr.Val == "app" || attr.Val == "__next") {
			result.HasRootDiv = true
			return
		}
	}
}

// analyzePage categorizes the page based on probe results
func analyzePage(result *ProbeResult) PageCategory {
	// Type B: Hydrated/JSON - Data in script tags
	if result.HasNextData || result.HasInitialState {
		return CategoryHydrated
	}

	// Type C: Heavy JS - Small HTML with root div
	if result.ContentLength < 5000 && result.HasRootDiv {
		return CategoryHeavyJS
	}

	// Type A: Static - Large HTML with content
	if result.ContentLength > 50000 {
		return CategoryStatic
	}

	// If it has OG tags and reasonable size, likely static
	if result.HasOGTags && result.ContentLength > 10000 {
		return CategoryStatic
	}

	return CategoryUnknown
}

// printProbeResult displays the analysis results
func printProbeResult(result *ProbeResult) {
	fmt.Println("\n=== Probe Results ===")
	fmt.Printf("URL: %s\n", result.URL)
	fmt.Printf("Status: %d\n", result.StatusCode)
	fmt.Printf("Content Length: %d bytes (%.1f KB)\n", result.ContentLength, float64(result.ContentLength)/1024)
	fmt.Printf("\nStructure Analysis:\n")
	fmt.Printf("  - Has OG Tags: %v\n", result.HasOGTags)
	if result.OGTitle != "" {
		fmt.Printf("    - OG Title: %s\n", result.OGTitle)
	}
	fmt.Printf("  - Has __NEXT_DATA__: %v\n", result.HasNextData)
	fmt.Printf("  - Has __INITIAL_STATE__: %v\n", result.HasInitialState)
	fmt.Printf("  - Has Root Div: %v\n", result.HasRootDiv)
	
	fmt.Printf("\n=== Category: %s ===\n", result.Category)
	
	switch result.Category {
	case CategoryStatic:
		fmt.Println("✓ Strategy: Use fast HTML parser (goquery)")
	case CategoryHydrated:
		fmt.Println("✓ Strategy: Extract and parse embedded JSON")
	case CategoryHeavyJS:
		fmt.Println("✓ Strategy: Use browser automation (Playwright/Chromedp)")
	case CategoryUnknown:
		fmt.Println("⚠ Strategy: Manual inspection needed")
	}
}

// loadConfig loads the data extraction configuration
func loadConfig(path string) (*DataConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config DataConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// printExtractedData displays the extracted data as JSON
func printExtractedData(data ExtractedData) {
	fmt.Println("\n=== Extracted Data ===")
	output, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting output: %v\n", err)
		return
	}
	fmt.Println(string(output))
}

// saveToDataDir saves extracted data to /data directory as JSON
func saveToDataDir(data ExtractedData, url string) error {
	// Create data directory relative to current working directory
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Generate filename from timestamp and property ID if available
	timestamp := time.Now().Format("20060102-150405")
	propertyID := ""
	// Try provider_id first, then property_id
	if id, ok := data["provider_id"].(string); ok && id != "" {
		propertyID = "_" + id
	} else if id, ok := data["property_id"].(string); ok && id != "" {
		propertyID = "_" + id
	}
	filename := fmt.Sprintf("property_%s%s.json", timestamp, propertyID)
	filePath := filepath.Join(dataDir, filename)

	// Marshal data to JSON
	output, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filePath, output, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("  → Saved to: %s\n", filePath)
	return nil
}
