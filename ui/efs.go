// Package ui embeds HTML templates for the web interface into the compiled binary.
package ui

import "embed"

// Files holds the embedded frontend template filesystem rooted at ui/.
//
//go:embed "html"
var Files embed.FS
