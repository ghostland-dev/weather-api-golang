// Package web embeds the static demo page.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var static embed.FS

// Files is the static demo site, rooted at the static folder.
var Files, _ = fs.Sub(static, "static")
