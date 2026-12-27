package fanout

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

const (
	maxPrompts = 100
	maxBody    = 1 << 20 // 1 MiB
)

type batchRequest struct {
	Prompts []string `json:"prompts"`
}

type batchResponse struct {
	Results []Result `json:"results"`
}

// Handler exposes a Runner over HTTP.
func Handler(r *Runner) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /v1/batch", func(w http.ResponseWriter, req *http.Request) {
		dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, maxBody))
		dec.DisallowUnknownFields() // the closest thing to Pydantic's extra="forbid"

		var body batchRequest
		if err := dec.Decode(&body); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		if n := len(body.Prompts); n == 0 || n > maxPrompts {
			http.Error(w, "send 1 to 100 prompts", http.StatusUnprocessableEntity)
			return
		}

		// req.Context() is cancelled when the client disconnects, so
		// abandoned requests stop calling the provider.
		results := r.Run(req.Context(), body.Prompts)

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(batchResponse{Results: results}); err != nil {
			slog.Error("write response", "err", err)
		}
	})
	return mux
}
