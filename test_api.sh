#!/bin/bash

# Quick test script for the scraper API

BASE_URL="http://localhost:8080"

echo "==================================="
echo "Testing Scraper API"
echo "==================================="
echo ""

# Test 1: Health check
echo "1. Testing health endpoint..."
curl -s "$BASE_URL/health" | jq '.'
echo ""
echo ""

# Test 2: Scrape example.com
echo "2. Scraping example.com for title and description..."
curl -s -X POST "$BASE_URL/scrape" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "type": "website",
    "fields": [
      {"name": "title", "selector": "h1"},
      {"name": "description", "selector": "p"}
    ]
  }' | jq '.'
echo ""
echo ""

# Test 3: Scrape with OpenGraph tags
echo "3. Scraping with OpenGraph meta tags..."
curl -s -X POST "$BASE_URL/scrape" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "type": "article",
    "fields": [
      {"name": "og_title", "selector": "meta[property=\"og:title\"]", "attr": "content"},
      {"name": "og_description", "selector": "meta[property=\"og:description\"]", "attr": "content"}
    ]
  }' | jq '.'
echo ""

echo "==================================="
echo "Tests completed!"
echo "==================================="
