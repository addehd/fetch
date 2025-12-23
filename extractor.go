package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// DataConfig defines what data to extract
type DataConfig struct {
	Sites []SiteConfig `json:"sites"`
}

// SiteConfig defines extraction config for a specific site
type SiteConfig struct {
	Name       string        `json:"name"`
	URLPattern string        `json:"url_pattern"`
	Type       string        `json:"type"` // The object type to extract (e.g. "property", "product", "article")
	Fields     []FieldConfig `json:"fields"`
}

// FieldConfig defines how to extract a single field
type FieldConfig struct {
	Name     string `json:"name"`
	Selector string `json:"selector"`
	Attr     string `json:"attr,omitempty"`
	JSONPath string `json:"json_path,omitempty"` // For hydrated pages
}

// ExtractedData holds the scraped data
type ExtractedData map[string]interface{}

// GetSiteConfig returns the site config that matches the URL
func (c *DataConfig) GetSiteConfig(url string) (*SiteConfig, error) {
	for _, site := range c.Sites {
		if strings.Contains(url, site.URLPattern) {
			return &site, nil
		}
	}
	return nil, fmt.Errorf("no matching site configuration found for URL: %s", url)
}

// Extractor handles data extraction based on page category
type Extractor struct {
	result     *ProbeResult
	siteConfig *SiteConfig
}

// NewExtractor creates a new extractor
func NewExtractor(result *ProbeResult, siteConfig *SiteConfig) *Extractor {
	return &Extractor{
		result:     result,
		siteConfig: siteConfig,
	}
}

// Extract performs the extraction based on page category
func (e *Extractor) Extract() (ExtractedData, error) {
	switch e.result.Category {
	case CategoryStatic:
		return e.extractStatic()
	case CategoryHydrated:
		return e.extractHydrated()
	case CategoryHeavyJS:
		return nil, fmt.Errorf("heavy JS pages require browser automation (not implemented)")
	default:
		return nil, fmt.Errorf("unknown page category")
	}
}

// extractStatic extracts data from static HTML
func (e *Extractor) extractStatic() (ExtractedData, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(e.result.RawHTML))
	if err != nil {
		return nil, err
	}

	data := make(ExtractedData)

	// First try to extract embedded JSON data from script tags
	embeddedData := e.extractEmbeddedJSON(doc)
	if len(embeddedData) > 0 {
		// Merge embedded data
		for k, v := range embeddedData {
			data[k] = v
		}
	}

	// Then extract fields from config
	for _, field := range e.siteConfig.Fields {
		var value string

		if field.Attr != "" {
			// Extract attribute
			value, _ = doc.Find(field.Selector).Attr(field.Attr)
		} else {
			// Extract text content
			value = strings.TrimSpace(doc.Find(field.Selector).First().Text())
		}

		if value != "" {
			data[field.Name] = value
		}
	}

	return data, nil
}

// extractHydrated extracts data from pages with JSON in script tags
func (e *Extractor) extractHydrated() (ExtractedData, error) {
	data := make(ExtractedData)

	// Find and parse __NEXT_DATA__
	if e.result.HasNextData {
		jsonData, err := e.extractNextData()
		if err == nil {
			// Extract fields using JSON paths
			for _, field := range e.siteConfig.Fields {
				if field.JSONPath != "" {
					value := extractJSONPath(jsonData, field.JSONPath)
					if value != nil {
						data[field.Name] = value
					}
				}
			}
			return data, nil
		}
	}

	// Try to extract window.__INITIAL_STATE__
	if e.result.HasInitialState {
		jsonData, err := e.extractInitialState()
		if err == nil {
			for _, field := range e.siteConfig.Fields {
				if field.JSONPath != "" {
					value := extractJSONPath(jsonData, field.JSONPath)
					if value != nil {
						data[field.Name] = value
					}
				}
			}
			return data, nil
		}
	}

	return nil, fmt.Errorf("failed to extract JSON data")
}

// extractNextData extracts __NEXT_DATA__ from script tag
func (e *Extractor) extractNextData() (map[string]interface{}, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(e.result.RawHTML))
	if err != nil {
		return nil, err
	}

	var jsonStr string
	doc.Find("script#__NEXT_DATA__").Each(func(i int, s *goquery.Selection) {
		jsonStr = s.Text()
	})

	if jsonStr == "" {
		return nil, fmt.Errorf("__NEXT_DATA__ not found")
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, err
	}

	return data, nil
}

// extractInitialState extracts window.__INITIAL_STATE__ from script tag
func (e *Extractor) extractInitialState() (map[string]interface{}, error) {
	re := regexp.MustCompile(`window\.__INITIAL_STATE__\s*=\s*({.*?});`)
	matches := re.FindStringSubmatch(e.result.RawHTML)

	if len(matches) < 2 {
		return nil, fmt.Errorf("__INITIAL_STATE__ not found")
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(matches[1]), &data); err != nil {
		return nil, err
	}

	return data, nil
}

// extractJSONPath extracts a value from nested JSON using dot notation
func extractJSONPath(data map[string]interface{}, path string) interface{} {
	parts := strings.Split(path, ".")
	current := interface{}(data)

	for _, part := range parts {
		switch v := current.(type) {
		case map[string]interface{}:
			if val, ok := v[part]; ok {
				current = val
			} else {
				return nil
			}
		default:
			return nil
		}
	}

	return current
}

// extractEmbeddedJSON finds and extracts JSON data embedded in script tags
func (e *Extractor) extractEmbeddedJSON(doc *goquery.Document) ExtractedData {
	data := make(ExtractedData)

	// Look for script tags with JSON data
	doc.Find("script[type='application/json']").Each(func(i int, s *goquery.Selection) {
		jsonStr := s.Text()
		var jsonData map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &jsonData); err == nil {
			// Try to find property-specific data
			if props, ok := jsonData["props"].(map[string]interface{}); ok {
				if pageProps, ok := props["pageProps"].(map[string]interface{}); ok {
					if home, ok := pageProps["home"].(map[string]interface{}); ok {
						e.extractPropertyData(home, data)
					}
				}
			}
		}
	})

	return data
}

// extractPropertyData extracts relevant property information from JSON
func (e *Extractor) extractPropertyData(home map[string]interface{}, data ExtractedData) {
	// Extract basic property info
	if id, ok := home["id"].(string); ok {
		data["property_id"] = id
	}
	if address, ok := home["address"].(string); ok {
		data["address"] = address
	}
	if city, ok := home["city"].(string); ok {
		data["city"] = city
	}
	if postalCode, ok := home["postal_code"].(string); ok {
		data["postal_code"] = postalCode
	}
	if area, ok := home["area"].(string); ok {
		data["area"] = area
	}
	if municipality, ok := home["municipality"].(string); ok {
		data["municipality"] = municipality
	}

	// Extract property details
	if livingSpace, ok := home["living_space"].(float64); ok {
		data["living_space"] = livingSpace
	}
	if rooms, ok := home["rooms"].(float64); ok {
		data["rooms"] = rooms
	}
	if bedrooms, ok := home["bedrooms"].(float64); ok {
		data["bedrooms"] = bedrooms
	}
	if monthlyFee, ok := home["monthly_fee"].(float64); ok {
		data["monthly_fee"] = monthlyFee
	}
	if buildingYear, ok := home["building_year"].(float64); ok {
		data["building_year"] = int(buildingYear)
	}
	if propertyType, ok := home["property_type"].(string); ok {
		data["property_type"] = propertyType
	}

	// Extract pricing
	if price, ok := home["price"].(map[string]interface{}); ok {
		if startingPrice, ok := price["startingPrice"].(float64); ok {
			data["starting_price"] = startingPrice
		}
	}

	// Extract status
	if status, ok := home["status"].(string); ok {
		data["status"] = status
	}

	// Extract broker info
	if brokers, ok := home["brokers"].([]interface{}); ok && len(brokers) > 0 {
		if broker, ok := brokers[0].(map[string]interface{}); ok {
			brokerInfo := make(map[string]interface{})
			if name, ok := broker["name"].(string); ok {
				brokerInfo["name"] = name
			}
			if email, ok := broker["email"].(string); ok {
				brokerInfo["email"] = email
			}
			if phone, ok := broker["phone"].(string); ok {
				brokerInfo["phone"] = phone
			}
			data["broker"] = brokerInfo
		}
	}

	// Extract coordinates
	if lat, ok := home["latitude"].(float64); ok {
		data["latitude"] = lat
	}
	if lon, ok := home["longitude"].(float64); ok {
		data["longitude"] = lon
	}
}
