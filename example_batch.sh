#!/bin/bash

# Example: Batch scraping multiple URLs
# This demonstrates the intelligent detection in action

echo "=== Batch Scraping Demo ==="
echo ""

echo "Testing Erik Olsson (Real estate listing):"
go run . "https://www.erikolsson.se/homes/OBJ5NBZMSR2MKXVLF3QBV" config.json
echo ""
echo "---"
echo ""

echo "Testing a simple page:"
go run . "https://example.com" config.json || echo "⚠️ Correctly identified as uncategorizable"
echo ""

echo "=== Demo Complete ===" 
