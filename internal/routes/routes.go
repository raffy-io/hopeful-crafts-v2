package routes

import (
	"hopefulcraftsv2/internal/handler"
	"net/http"
)


func HomeRoutes(mux *http.ServeMux, home *handler.HomeHandler) {
	// Homepage routes
	mux.HandleFunc("GET /{$}", home.Index)
	mux.HandleFunc("GET /admin/homepage/edit", home.Edit)
	mux.HandleFunc("POST /admin/homepage/upsert", home.Upsert)
}
