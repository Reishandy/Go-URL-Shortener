// Package ui embeds HTML templates and static assets for the web interface into the compiled binary.
package ui

import "embed"

// Files holds the embedded frontend templates and static assets rooted at ui/.
//
//go:embed "html" "static"
var Files embed.FS
