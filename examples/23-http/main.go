package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
)

func getJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id != "j1" {
		http.Error(w, "no such job", http.StatusNotFound)
		return // forgetting this return is a classic bug
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"id": id}); err != nil {
		log.Print(err)
	}
}

// Middleware: takes a handler, returns a handler. A decorator, in Python terms.
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", "req-1")
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/jobs/{id}", getJob)

	// A real program calls http.Server.ListenAndServe. This one uses a test
	// server on a random port so it can call itself and exit.
	srv := httptest.NewServer(requestID(mux))
	defer srv.Close()

	for _, path := range []string{"/v1/jobs/j1", "/v1/jobs/nope"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			log.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close() // always, or connections leak
		fmt.Println(resp.StatusCode, resp.Header.Get("X-Request-ID"), strings.TrimSpace(string(body)))
	}
}
