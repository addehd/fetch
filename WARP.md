# WARP.md

This file provides guidance to WARP (warp.dev) when working with code in this repository.

## Project Overview

A config-driven intelligent web scraper that automatically detects page type and selects the optimal extraction strategy. Works with any website - you provide:
1. A URL to scrape
2. A config file specifying what data fields to extract
3. The scraper automatically determines the best extraction method and saves structured JSON output

## Commands

### Development
```bash
# Install dependencies
go mod tidy

# Run scraper (using wrapper script)
./scrape.sh <url>

# Run scraper (direct)
go run main.go extractor.go <url> <config.json>

# Example
./scrape.sh "https://example.com/page-to-scrape"

# Batch scraping example
./example_batch.sh
```

### Building
```bash
# Build binary
go build -o hem main.go extractor.go

# Run built binary
./hem <url> config.json
```

## Architecture

This project implements a **three-step intelligent scraping pipeline**:

### Step 1: The Prober (`main.go:probeURL`)
- Makes a **single lightweight HTTP request** with custom User-Agent
- Analyzes HTML structure using `golang.org/x/net/html`
- Detects page characteristics:
  - OpenGraph meta tags
  - Content-Length (determines if data is in HTML or client-rendered)
  - JSON data in script tags (`__NEXT_DATA__`, `window.__INITIAL_STATE__`)
  - SPA root divs (`#root`, `#app`, `#__next`)
- Returns a `ProbeResult` with all findings

### Step 2: The Analyzer (`main.go:analyzePage`)
- **No network I/O** - analyzes ProbeResult
- Categorizes pages into:
  - **Type A (Static)**: Data in HTML (>50KB) → Use fast goquery parser
  - **Type B (Hydrated)**: React/Next.js with JSON in script tags → Extract JSON
  - **Type C (Heavy JS)**: Client-side rendered (<5KB with root div) → Requires browser automation
  - **Unknown**: Manual inspection needed

### Step 3: The Extractor (`extractor.go`)
- Config-driven extraction based on page category
- For **Static pages**: Uses goquery with CSS selectors
- For **Hydrated pages**: Parses embedded JSON with JSON path support
- For **Heavy JS pages**: Detection works but requires Playwright/chromedp (not yet implemented)

## Key Files

- `main.go` - Steps 1 & 2: Prober and Analyzer logic, includes ProbeResult types
- `extractor.go` - Step 3: Extraction strategies, includes field configuration and JSON path parsing
- `config.json` - Data extraction configuration (CSS selectors and JSON paths)
- `scrape.sh` - Wrapper script for convenience
- `data/` - Output directory for scraped JSON files (auto-created)

## Configuration System

The scraper is **config-driven** - the key is mapping URLs to data fields you want to extract. The `config.json` file defines what data to extract from any page:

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
    }
  ]
}
```

### Field Configuration Options
- `selector` - CSS selector to find element
- `attr` - (Optional) Extract attribute instead of text content
- `json_path` - (Optional) For hydrated pages, dot notation path (e.g. "props.pageProps.listing.price")

Note: JSON path support is basic - does not yet support array indexing or wildcards.

## Output Behavior

All scraped data automatically saves to `data/` directory:
- Filename format: `property_YYYYMMDD-HHMMSS_<property_id>.json`
- Pretty-printed JSON for readability
- Directory created automatically if it doesn't exist

## Design Principles

1. **Single HTTP Request** - All analysis done on first fetch to minimize latency
2. **Right Tool for Job** - Avoid expensive browser automation when fast HTML parsing works
3. **Config-Driven** - Adapt to new sites without code changes
4. **Separate Concerns** - Each step has clear responsibility (probe → analyze → extract)

## Known Limitations

- Heavy JS pages (Type C) are detected but extraction requires browser automation (chromedp/Playwright not implemented)
- JSON path extraction doesn't support array indexing yet
- No rate limiting or retry logic
- No concurrent processing (single URL at a time)

## Future Enhancements (from README.md)

When extending this codebase:
1. Add goroutine pool for concurrent URL processing
2. Implement browser automation for Type C pages using chromedp or Playwright
3. Enhance JSON path parser to support array indexing and wildcards
4. Add caching layer for probe results
5. Implement rate limiting per domain
6. Add retry logic with exponential backoff
