// Package typeface bundles the UI fonts without making external requests.
package typeface

import (
	"bytes"
	_ "embed"
	"encoding/base64"
)

// Fontsource variable Latin WOFF2, Bricolage Grotesque 5.3.2 and DM Sans 5.3.1.
//
//go:embed bricolage-grotesque.woff2
var display []byte

//go:embed dm-sans.woff2
var body []byte

//go:embed style.css
var style []byte

// Apply runs during page initialization, never on customer content.
func Apply(page []byte) []byte {
	css := bytes.Replace(style, []byte("DISPLAY_FONT"), []byte(base64.StdEncoding.EncodeToString(display)), 1)
	css = bytes.Replace(css, []byte("BODY_FONT"), []byte(base64.StdEncoding.EncodeToString(body)), 1)
	return bytes.Replace(page, []byte("</style>"), append(css, []byte("</style>")...), 1)
}
