package ui

import (
	"embed"
	"io/fs"
)

//go:embed dist
var assets embed.FS

// FS returns the embedded UI file tree rooted at dist.
func FS() (fs.FS, error) {
	return fs.Sub(assets, "dist")
}
