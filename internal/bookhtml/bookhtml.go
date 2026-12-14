// Package bookhtml embeds the built book so `learngo book` works offline
// with nothing but the Go toolchain installed.
//
// The html directory is generated: run `go run ./cmd/learngo build-book`
// after editing anything under book/ or listings/. `learngo verify` fails
// if it is stale.
package bookhtml

import (
	"embed"
	"io/fs"
)

//go:embed all:html
var files embed.FS

// FS returns the built book, rooted at its index.html.
func FS() fs.FS {
	sub, err := fs.Sub(files, "html")
	if err != nil {
		panic(err) // cannot happen: "html" is a valid embedded directory
	}
	return sub
}
