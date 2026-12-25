package main

import (
	"encoding/json"
	"net/http"

	"github.com/white66-7/imageor/internal/analyzer"
	"github.com/white66-7/imageor/internal/source"
)

func handler(w http.ResponseWriter, r *http.Request) {
	imgURL := r.URL.Query().Get("img")
	if imgURL == "" {
		http.Error(w, "缺少 img 参数", http.StatusBadRequest)
		return
	}

	loader := source.NewURLLoader(imgURL)
	img, err := loader.Load(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	result := analyzer.AnalyzeTone(img)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/api", handler)
	http.ListenAndServe(":3000", nil)
}
