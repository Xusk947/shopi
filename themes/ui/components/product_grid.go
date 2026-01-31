package components

import (
	"encoding/json"
)

var ProductGridTemplate = json.RawMessage(`{
	"type": "collection",
	"settings": {
		"display": "grid",
		"columns": 4,
		"gap": "1rem"
	},
	"item_template": {
		"Card": {
			"$Product": {
				"style": { "border": "1px solid #eee", "padding": "1rem" },
				"elements": ["image", "title", "price", "button"]
			}
		}
	}
}`)
