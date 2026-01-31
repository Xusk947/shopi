package components

import (
	"encoding/json"
)

var TextTemplate = json.RawMessage(`{
	"props": {
		"heading": { "default": "Talk about your brand" },
		"content": { "default": "Share information about your brand with your customers. Describe a product, share announcements, or welcome customers to your store." },
		"alignment": { "default": "center" }
	}
}`)
