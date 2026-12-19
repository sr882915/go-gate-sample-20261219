// Package invoices exposes invoice report fields over a loopback-testable API.
package invoices

import (
	"encoding/json"
	"example.org/invoices/reportfmt"
	"net/http"
)

type Field struct {
	Display string `json:"display"`
}

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/invoice/preview", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		v := r.URL.Query()
		text, status := reportfmt.Apply(v.Get("format"), v.Get("value"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(Field{text})
	})
	return mux
}
