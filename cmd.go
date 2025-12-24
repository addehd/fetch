package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// RunCLI runs the scraper in CLI mode (original behavior)
func RunCLI(args []string) {
	if len(args) < 2 {
		log.Fatal("Usage: fetch <url> <config.json>")
	}

	url := args[0]
	configPath := args[1]

	// Load config
	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Match URL to site config
	siteConfig, err := config.GetSiteConfig(url)
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}
	fmt.Printf("Using config for: %s (type: %s)\n", siteConfig.Name, siteConfig.Type)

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
	extractor := NewExtractor(result, siteConfig)
	data, err := extractor.Extract()
	if err != nil {
		log.Fatalf("Extraction failed: %v", err)
	}

	// Output extracted data
	printExtractedData(data)

	// Save to /data directory
	if err := saveToDataDir(data, url, siteConfig.Type); err != nil {
		log.Printf("Warning: Failed to save to data directory: %v", err)
	} else {
		fmt.Println("\n✓ Data saved to /data directory")
	}
}

// RunAPI runs the scraper as an HTTP API server
func RunAPI(port string) {
	server := NewAPIServer(port)
	if err := server.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// printProbeResult displays the analysis results (moved from main.go)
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

// printExtractedData displays the extracted data as JSON (moved from main.go)
func printExtractedData(data ExtractedData) {
	fmt.Println("\n=== Extracted Data ===")
	output, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting output: %v\n", err)
		return
	}
	fmt.Println(string(output))
}

// loadConfig loads the data extraction configuration (moved from main.go)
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

// saveToDataDir saves extracted data to /data directory as JSON
func saveToDataDir(data ExtractedData, url string, objectType string) error {
	// Create data directory relative to current working directory
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Generate filename from timestamp and ID if available
	timestamp := time.Now().Format("20060102-150405")
	objectID := ""
	// Try to find an ID field - look for provider_id, property_id, product_id, id, etc.
	if id, ok := data["provider_id"].(string); ok && id != "" {
		objectID = "_" + id
	} else if id, ok := data["property_id"].(string); ok && id != "" {
		objectID = "_" + id
	} else if id, ok := data["product_id"].(string); ok && id != "" {
		objectID = "_" + id
	} else if id, ok := data["id"].(string); ok && id != "" {
		objectID = "_" + id
	}
	filename := fmt.Sprintf("%s_%s%s.json", objectType, timestamp, objectID)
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
