# API Implementation - Change Summary

## What Was Added

Your scraper now supports **two modes of operation**:

### 1. CLI Mode (Original)
- Works exactly as before with config files
- `./fetch <url> config.json`

### 2. API Mode (NEW!)
- HTTP REST API server
- Dynamic field configuration via JSON requests
- No config files needed
- `./fetch serve [port]`

## New Files

1. **api.go** - HTTP API server implementation
   - `POST /scrape` endpoint for scraping
   - `GET /health` endpoint for health checks
   - Request/response JSON structures

2. **cmd.go** - Mode handlers
   - `RunCLI()` - Original CLI behavior
   - `RunAPI()` - Start API server
   - Utility functions moved from main.go

3. **API.md** - Complete API documentation
   - Endpoint specifications
   - Request/response formats
   - Usage examples with curl

4. **examples.http** - Example API requests
   - Health check
   - Static page scraping
   - OpenGraph extraction
   - Hydrated page (Next.js) extraction

5. **test_api.sh** - Test script
   - Automated API testing
   - Multiple test cases

## Modified Files

1. **main.go**
   - Updated to support both CLI and API modes
   - Added mode detection (CLI vs `serve`)
   - Cleaned up (moved functions to cmd.go)

2. **README.md**
   - Added API mode documentation
   - Updated usage examples
   - Updated features list
   - Updated project structure

## How to Use

### Start the API Server
```bash
# Build first
go build -o fetch

# Default port (8080)
./fetch serve

# Custom port
./fetch serve 3000
```

### Make API Requests
```bash
# Example: Scrape a page
curl -X POST http://localhost:8080/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "fields": [
      {"name": "title", "selector": "h1"}
    ]
  }'
```

### Test the API
```bash
# Make sure server is running first in another terminal
./test_api.sh
```

## API Request Format

```json
{
  "url": "https://example.com",          // Required
  "type": "product",                     // Optional (for saved filenames)
  "fields": [                            // Required
    {
      "name": "title",                   // Field name in output
      "selector": "h1",                  // CSS selector
      "attr": "content",                 // Optional: extract attribute
      "json_path": "props.pageProps.id"  // For hydrated pages
    }
  ]
}
```

## API Response Format

### Success
```json
{
  "success": true,
  "url": "https://example.com",
  "category": "static",
  "data": {
    "title": "Example Domain"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Error
```json
{
  "success": false,
  "error": "probe failed: connection timeout",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## Key Features

- **No Config Files**: Field configuration in request body
- **Same Intelligence**: Uses the same 3-step probe → analyze → extract pipeline
- **Automatic Detection**: Still detects static/hydrated/heavy_js pages
- **Optional File Saving**: Set `SAVE_TO_DISK=true` to enable automatic file saving
- **Backwards Compatible**: CLI mode works exactly as before

## Environment Variables

- `SAVE_TO_DISK=true` - Enable automatic file saving in API mode (off by default)

## Next Steps

1. Start the server: `./fetch serve 8080`
2. Test with: `./test_api.sh`
3. Read full docs: `API.md`
4. Try examples: `examples.http`

## Architecture Unchanged

The core 3-step architecture remains the same:
1. **Probe** - Lightweight HTTP request and analysis
2. **Analyze** - Categorize page type
3. **Extract** - Use optimal strategy based on page type

The API just provides an alternative interface for invoking this pipeline!
