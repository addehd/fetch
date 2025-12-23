# Configuration Guide

## Overview

The scraper uses a config-driven approach where you define **multiple sites** with different extraction rules. Each site configuration specifies:
- What URLs it matches
- What type of object to extract (e.g., "property", "product", "article")
- What data fields to extract from the page

## Config Structure

```json
{
  "sites": [
    {
      "name": "Site Name",
      "url_pattern": "domain.com",
      "type": "object_type",
      "fields": [...]
    }
  ]
}
```

### Site Configuration Fields

- **`name`** (string): Human-readable name for the site
- **`url_pattern`** (string): URL substring to match (e.g., "example.com", "shop.site.com/products")
- **`type`** (string): The object type you're extracting (e.g., "property", "product", "article", "listing")
- **`fields`** (array): List of field extraction rules

### Field Configuration Options

Each field can have:

- **`name`** (string): Name for the extracted field
- **`selector`** (string): CSS selector to find the element
- **`attr`** (string, optional): Extract attribute value instead of text content
- **`json_path`** (string, optional): For hydrated pages with embedded JSON (e.g., Next.js)

## How URL Matching Works

When you run the scraper, it:
1. Loads all site configs from `config.json`
2. Checks each site's `url_pattern` against your URL
3. Uses the **first matching** site config for extraction

The matching is simple substring matching - if the pattern appears anywhere in the URL, it's a match.

## Examples

### Real Estate Site (Static HTML)

```json
{
  "name": "Real Estate Site",
  "url_pattern": "realestate.com",
  "type": "property",
  "fields": [
    {
      "name": "title",
      "selector": "meta[property='og:title']",
      "attr": "content"
    },
    {
      "name": "price",
      "selector": ".price-display"
    },
    {
      "name": "bedrooms",
      "selector": ".bedrooms",
      "attr": "data-count"
    }
  ]
}
```

### E-commerce Product Page

```json
{
  "name": "Amazon-style Product",
  "url_pattern": "shop.example.com/product",
  "type": "product",
  "fields": [
    {
      "name": "product_id",
      "selector": "meta[property='product:retailer_item_id']",
      "attr": "content"
    },
    {
      "name": "title",
      "selector": "h1.product-title"
    },
    {
      "name": "price",
      "selector": ".product-price",
      "attr": "data-price"
    },
    {
      "name": "brand",
      "selector": ".brand-name"
    },
    {
      "name": "rating",
      "selector": ".rating-value",
      "attr": "data-rating"
    }
  ]
}
```

### Next.js Site (Hydrated with JSON)

For sites with `__NEXT_DATA__` or `window.__INITIAL_STATE__`:

```json
{
  "name": "Next.js Listing Site",
  "url_pattern": "nextjs-app.com",
  "type": "listing",
  "fields": [
    {
      "name": "id",
      "json_path": "props.pageProps.listing.id"
    },
    {
      "name": "title",
      "json_path": "props.pageProps.listing.title"
    },
    {
      "name": "price",
      "json_path": "props.pageProps.listing.price"
    }
  ]
}
```

### Blog/News Article

```json
{
  "name": "Tech Blog",
  "url_pattern": "blog.example.com",
  "type": "article",
  "fields": [
    {
      "name": "title",
      "selector": "meta[property='og:title']",
      "attr": "content"
    },
    {
      "name": "author",
      "selector": "meta[name='author']",
      "attr": "content"
    },
    {
      "name": "published_date",
      "selector": "meta[property='article:published_time']",
      "attr": "content"
    },
    {
      "name": "content",
      "selector": "article .content"
    }
  ]
}
```

## Output Files

Extracted data is saved to the `data/` directory with filenames formatted as:

```
{type}_{timestamp}_{id}.json
```

For example:
- `property_20241223-143022_abc123.json`
- `product_20241223-143145_xyz789.json`
- `article_20241223-143301.json` (if no ID field found)

The scraper automatically looks for common ID fields:
- `provider_id`
- `property_id`
- `product_id`
- `id`

## Tips

1. **URL Patterns**: Use the most specific pattern that will match your target pages
   - ✅ `"shop.example.com/products"` - specific
   - ⚠️ `"example.com"` - might match too broadly

2. **Ordering**: If multiple patterns could match, put more specific ones first in the config

3. **Object Types**: Use meaningful names that describe what you're extracting:
   - `property`, `product`, `article`, `listing`, `event`, `job`, etc.

4. **Testing**: Start with a simple config and gradually add more fields as you inspect the HTML structure

5. **JSON Paths**: For hydrated sites, inspect the `__NEXT_DATA__` script tag to find the correct path
   - Use dot notation: `props.pageProps.data.items`
   - Array indexing is not yet supported
