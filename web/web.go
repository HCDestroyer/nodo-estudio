// Package web holds the page of Nodo Estudio, built from ui (npm run build).
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// UI is the built page.
func UI() fs.FS {
	f, _ := fs.Sub(dist, "dist")
	return f
}
