#!/bin/bash
# Property scraper wrapper script

# Check if URL is provided
if [ $# -eq 0 ]; then
    echo "Usage: ./scrape.sh <url>"
    echo "Example: ./scrape.sh https://www.erikolsson.se/homes/OBJ5NBZMSR2MKXVLF3QBV"
    exit 1
fi

URL="$1"
CONFIG="${CONFIG:-config.json}"

# Run the scraper
go run main.go extractor.go "$URL" "$CONFIG"
