package static

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var dist embed.FS

func FS() http.FileSystem {
	fsys, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}

	return http.FS(fsys)
}

func AssetsFS() http.FileSystem {
	fsys, err := fs.Sub(dist, "dist/assets")
	if err != nil {
		panic(err)
	}

	return http.FS(fsys)
}

//go:embed dist/index.html
var indexHTML []byte

func IndexHTML() []byte {
	return indexHTML
}
