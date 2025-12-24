package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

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
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Check for API server mode
	if os.Args[1] == "serve" {
		port := "8080"
		if len(os.Args) >= 3 {
			port = os.Args[2]
		}
		RunAPI(port)
		return
	}

	// CLI mode (original behavior)
	RunCLI(os.Args[1:])
}

func printUsage() {
	fmt.Println("fetch - Intelligent web scraper")
	fmt.Println("\nUsage:")
	fmt.Println("  CLI mode:  fetch <url> <config.json>")
	fmt.Println("  API mode:  fetch serve [port]")
	fmt.Println("\nExamples:")
	fmt.Println("  fetch https://example.com config.json")
	fmt.Println("  fetch serve 8080")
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

