// Package web embeds the built web app, so that the binary always carries the front that
// matches it. dist/ is produced by `npm run build`.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// Dist returns the built files.
func Dist() (fs.FS, error) { return fs.Sub(files, "dist") }
