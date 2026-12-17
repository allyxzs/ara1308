package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type exploreRequest struct {
	Pieces []Piece `json:"pieces"`
	Pecas  []Piece `json:"pecas"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1308", "porta": 13080})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := Explore(DemoPieces())
		writeJSON(w, 200, s)
	})
	mux.HandleFunc("/api/explore", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		pieces, err := parsePieces(raw)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		s, err := Explore(pieces)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s)
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1308 Cultural Heritage Explorer at http://127.0.0.1:13080")
	return http.ListenAndServe("127.0.0.1:13080", handler())
}
