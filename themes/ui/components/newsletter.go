package components

import (
	"encoding/json"
)

var NewsletterTemplate = json.RawMessage(`{
	"props": {
		"heading": { "default": "Subscribe to our emails" },
		"subtext": { "default": "Be the first to know about new collections and exclusive offers." },
		"placeholder": { "default": "Email" }
	}
}`)
