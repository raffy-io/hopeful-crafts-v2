package assets

import (
	"hopefulcraftsv2/ui"
	"io/fs"
	"net/http"
)

// Handler returns a handler that serves the embedded static files.
// We return the handler so the caller can decide the route pattern.
func Handler() (http.Handler, error) {
	staticFS, err := fs.Sub(ui.StaticFS, "static")
	if err != nil {
		return nil, err
	}

	return http.FileServer(http.FS(staticFS)), nil
}

