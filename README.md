# Intelligent Web Scraper

A smart, three-step web scraping architecture that automatically detects page type and chooses the optimal extraction strategy.

## Architecture

Based on the goals from `goals.md`, this implements a three-step intelligent scraping pipeline:

### Step 1: The Prober (Lightweight HTTP)
- Single GET request with custom User-Agent
- Analyzes HTML structure without heavy processing
- Checks for:
  - OpenGraph tags
  - Content length (detect if data is in HTML)
  - Script tags with JSON data (`__NEXT_DATA__`, `__INITIAL_STATE__`)
  - SPA root divs (`<div id="root">`)

### Step 2: The Analyzer (Decision Logic)
Categorizes pages into three types:

- **Type A (Static)**: Data is in HTML → Use fast goquery parser
- **Type B (Hydrated)**: React/Next.js with JSON in script tags → Extract and parse JSON
- **Type C (Heavy JS)**: Client-side rendered → Requires browser automation

### Step 3: The Final Request (Config-Driven Extraction)
- Receives page category and data config
- Applies appropriate extraction strategy
- Returns structured JSON data

## Usage

### CLI Mode (Original)

```bash
# Using the wrapper script
./scrape.sh <url>

# Or directly with config file
go run . <url> <config.json>

# Example
./scrape.sh "https://www.erikolsson.se/homes/OBJ5NBZMSR2MKXVLF3QBV"
```

The scraper will automatically save JSON output to the `data/` directory with timestamped filenames.

### API Mode (NEW!)

Run the scraper as an HTTP API server for dynamic, config-less scraping:

```bash
# Build and run server
go build -o fetch
./fetch serve 8080

# Or with go run
go run . serve 8080
```

Then make HTTP requests:

```bash
curl -X POST http://localhost:8080/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "fields": [
      {"name": "title", "selector": "h1"},
      {"name": "description", "selector": "p"}
    ]
  }'
```

**See [API.md](./API.md) for full API documentation.**

## Configuration

Create a `config.json` to define what data to extract:

```json
{
  "fields": [
    {
      "name": "title",
      "selector": "meta[property='og:title']",
      "attr": "content"
    },
    {
      "name": "price",
      "selector": ".price"
    },
    {
      "name": "description",
      "selector": "meta[property='og:description']",
      "attr": "content"
    }
  ]
}
```

### Field Configuration

- `name`: Output field name
- `selector`: CSS selector to find the element
- `attr` (optional): Extract attribute instead of text content
- `json_path` (optional): For hydrated pages, path to data in JSON (e.g., "props.pageProps.listing.price")

## Output

### Console Output

The scraper provides detailed analysis and extracted data:

```
Step 1: Probing URL...

Step 2: Analyzing page structure...

=== Probe Results ===
URL: https://example.com
Status: 200
Content Length: 163.1 KB

Structure Analysis:
  - Has OG Tags: true
  - Has __NEXT_DATA__: false
  - Has Root Div: false

=== Category: static ===
✓ Strategy: Use fast HTML parser (goquery)

Step 3: Extracting data...

=== Extracted Data ===
{
  "title": "Property Title",
  "description": "Property description...",
  "price": "1000000"
}
  → Saved to: data/property_20251223-174303_OBJ5NBZMSR2MKXVLF3QBV.json

✓ Data saved to /data directory
```

### JSON Files

All extracted data is automatically saved to the `data/` directory as JSON files:

- Filenames: `property_<timestamp>_<property_id>.json`
- Format: Pretty-printed JSON for easy reading
- Example: `data/property_20251223-174303_OBJ5NBZMSR2MKXVLF3QBV.json`

## Features

✅ **Intelligent Detection**: Automatically detects page type  
✅ **Config-Driven**: No code changes for different sites  
✅ **API & CLI Modes**: Use as HTTP API or command-line tool  
✅ **Dynamic Extraction**: Send configs via API without file creation  
✅ **Fast**: Minimal HTTP requests  
✅ **Extensible**: Easy to add new extraction strategies  
✅ **Multi-Broker Ready**: Works across different real estate sites  
✅ **JSON Output**: Saves all data to `data/` directory automatically  
✅ **Timestamped Files**: Each scrape creates a uniquely named file

## Current Limitations

- **Heavy JS pages** (Type C) detection works but requires browser automation implementation
- JSON path extraction is basic (no array indexing yet)

## Future Enhancements

1. **Goroutine Pool**: Process multiple URLs concurrently
2. **Browser Automation**: Add Playwright/Chromedp for Type C pages
3. **Advanced JSON Paths**: Support array indexing and wildcards
4. **Caching**: Cache probe results for repeat visits
5. **Rate Limiting**: Built-in rate limiting per domain
6. **Retry Logic**: Exponential backoff for failed requests

## Project Structure

```
fetch/
├── main.go          # Step 1 (Prober) & Step 2 (Analyzer) + entry point
├── extractor.go     # Step 3 (Extractor)
├── api.go           # HTTP API server
├── cmd.go           # CLI and API mode handlers
├── scrape.sh        # Convenience wrapper script
├── test_api.sh      # API testing script
├── config.json      # Data extraction configuration (CLI mode)
├── examples.http    # Example API requests
├── data/            # JSON output directory (auto-created)
├── API.md           # API documentation
├── goals.md         # Original architecture specification
└── README.md        # This file
```

## Dependencies

- `golang.org/x/net/html` - HTML parsing
- `github.com/PuerkitoBio/goquery` - jQuery-like selectors

Install with:
```bash
go mod tidy
```

## Why This Architecture?

This three-step approach is optimized for:

1. **Speed**: Single lightweight probe before heavy processing
2. **Efficiency**: Right tool for each page type
3. **Cost**: Avoid expensive browser automation when not needed
4. **Scalability**: Easy to parallelize with goroutines

Perfect for scraping multiple broker sites with different architectures!
