// Package static holds the app's own web files: its icons.
package static

import "embed"

//go:embed favicon.svg apple-touch-icon.png
var FS embed.FS
