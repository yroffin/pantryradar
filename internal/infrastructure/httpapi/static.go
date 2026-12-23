package httpapi

import (
	"io/fs"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// RegisterStatic serves the web app on every path no other route takes.
func RegisterStatic(se *core.ServeEvent, dist fs.FS) {
	files := apis.Static(dist, true)
	se.Router.GET("/{path...}", func(e *core.RequestEvent) error {
		path := e.Request.PathValue("path")
		// An unknown API path is an error, not a page of the app.
		if strings.HasPrefix(path, "api/") {
			return e.NotFoundError("", nil)
		}
		h := e.Response.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		// Files under assets/ carry a hash in their name. Everything else (index.html,
		// sw.js) must be checked each time, or phones would keep an old version.
		if strings.HasPrefix(path, "assets/") {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		return files(e)
	})
}
