# Scraper API Documentation

The scraper can now run as an HTTP API server, allowing you to scrape websites dynamically without creating config files.

## Starting the Server

```bash
# Build the binary first (optional)
go build -o fetch

# Start server on default port (8080)
./fetch serve

# Start server on custom port
./fetch serve 3000
```

## Endpoints

### Health Check
```
GET /health
```

Returns server status.

**Response:**
```json
{
  "status": "ok",
  "time": "2024-01-15T10:30:00Z"
}
```

### Scrape URL
```
POST /scrape
Content-Type: application/json
```

Scrapes a URL with the provided configuration.

**Request Body:**
```json
{
  "url": "https://example.com",
  "type": "product",
  "fields": [
    {
      "name": "title",
      "selector": "h1"
    },
    {
      "name": "price",
      "selector": ".price",
      "attr": "data-value"
    }
  ]
}
```

**Parameters:**
- `url` (required): The URL to scrape
- `type` (optional): Object type for saved files (default: "scraped_data")
- `fields` (required): Array of field configurations
  - `name`: Field name in output
  - `selector`: CSS selector (for static/HTML extraction)
  - `attr`: HTML attribute to extract (optional, defaults to text content)
  - `json_path`: JSON path for hydrated pages (e.g., "props.pageProps.data.title")

**Success Response (200):**
```json
{
  "success": true,
  "url": "https://example.com",
  "category": "static",
  "data": {
    "title": "Example Domain",
    "price": "99.99"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Error Response (4xx/5xx):**
```json
{
  "success": false,
  "error": "probe failed: connection timeout",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## Page Categories

The scraper automatically detects the page type:

- **static**: Traditional server-rendered HTML pages → Uses CSS selectors
- **hydrated**: Next.js/React pages with JSON in script tags → Uses JSON paths
- **heavy_js**: Client-side rendered SPAs → Requires browser automation (not yet implemented)
- **unknown**: Unable to determine → Manual inspection needed

## Usage Examples

### Example 1: Extract OpenGraph Meta Tags
```bash
curl -X POST http://localhost:8080/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/article",
    "type": "article",
    "fields": [
      {"name": "title", "selector": "meta[property=\"og:title\"]", "attr": "content"},
      {"name": "description", "selector": "meta[property=\"og:description\"]", "attr": "content"},
      {"name": "image", "selector": "meta[property=\"og:image\"]", "attr": "content"}
    ]
  }'
```

### Example 2: Extract from Next.js Page with JSON
```bash
curl -X POST http://localhost:8080/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://nextjs-site.com/product/123",
    "type": "product",
    "fields": [
      {"name": "id", "json_path": "props.pageProps.product.id"},
      {"name": "name", "json_path": "props.pageProps.product.name"},
      {"name": "price", "json_path": "props.pageProps.product.price"}
    ]
  }'
```

### Example 3: Extract with Text Content
```bash
curl -X POST http://localhost:8080/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://blog.example.com/post",
    "type": "blog_post",
    "fields": [
      {"name": "title", "selector": "h1.post-title"},
      {"name": "author", "selector": ".author-name"},
      {"name": "date", "selector": "time", "attr": "datetime"},
      {"name": "content", "selector": "article .content"}
    ]
  }'
```

## Environment Variables

- `SAVE_TO_DISK=true`: Enable automatic saving of scraped data to `/data` directory (disabled by default in API mode)

## CLI Mode

The original CLI mode still works:

```bash
# Using config file
./fetch https://example.com config.json

# Or with go run
go run . https://example.com config.json
```

## Differences from CLI Mode

| Feature | CLI Mode | API Mode |
|---------|----------|----------|
| Config source | JSON file | HTTP request body |
| URL matching | Pattern-based | Per-request |
| File saving | Always enabled | Optional (via env var) |
| Output | Terminal + file | JSON response |
| Verbose logging | Yes | No |

## Notes

- The API automatically detects page type and selects the optimal extraction strategy
- For hydrated pages, both `selector` and `json_path` can be provided; JSON path takes precedence if available
- Heavy JS pages (client-rendered SPAs) are detected but require browser automation (not yet implemented)
- The API does not save scraped data to disk by default; set `SAVE_TO_DISK=true` to enable
