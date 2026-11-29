package handler

import (
	"embed"
	"net/http"
)

//go:embed web/index.html
var webFiles embed.FS

func RegisterWebHandler(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page, err := webFiles.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "erro ao carregar a interface", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(page); err != nil {
			http.Error(w, "erro ao servir a interface", http.StatusInternalServerError)
		}
	})
}
