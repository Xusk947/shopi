package components

import (
	"encoding/json"
)

var HeroTemplate = json.RawMessage(`{
	"props": {
		"title": { "default": "Welcome to our Shop" },
		"subtitle": { "default": "Find the best products here" },
		"ctaText": { "default": "Shop Now" },
		"ctaLink": { "default": "/products" }
	}
}`)
