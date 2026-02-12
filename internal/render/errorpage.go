package render

import (
	"hopefulcraftsv2/ui/pages"
	"net/http"
)

func Error(w http.ResponseWriter, r *http.Request, message string, status int) {
    w.WriteHeader(status)
    // Always check errors on Render!
    err := pages.ErrorPage(message, status).Render(r.Context(), w)
    if err != nil {
        // Fallback if the template itself fails
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
    }
}
