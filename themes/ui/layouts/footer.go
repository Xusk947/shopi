package layouts

import (
	"encoding/json"
)

var FooterTemplate = json.RawMessage(`{
	"props": {
		"copyrightText": { "default": "© 2024 My Shop. All rights reserved." },
		"showSocialLinks": { "default": true }
	}
}`)
