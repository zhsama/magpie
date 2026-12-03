package gui

import "net/http"

// Cached frontends can still ask for rankings without contacting the statistics service.
func pluginCountRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/plugins/counts", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, map[string]any{"plugins": map[string]any{}, "servers": map[string]any{}, "liked": []string{}})
	})
}
