package layouts

import (
	"encoding/json"
)

var HeaderTemplate = json.RawMessage(`{
	"props": {
		"logoText": { "default": "Shop Name" },
		"showSearch": { "default": true },
		"showCart": { "default": true },
		"menuItems": { "default": [
			{"label": "Home", "href": "/"},
			{"label": "Catalog", "href": "/products"},
			{"label": "Contact", "href": "/contact"}
		]}
	}
}`)
