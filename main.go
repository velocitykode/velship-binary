// Command velship-binary is a minimal plain-Go HTTP server used as a velship
// "go-binary" app-type sample. No framework, single web process: it builds
// with `go build -o app .`, runs with `./app`, binds the PORT env var that
// velship injects, and serves a root page plus a /healthz probe.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "velship-binary is up: plain Go binary on :%s (path %s)\n", port, r.URL.Path)
	})

	addr := ":" + port
	log.Printf("velship-binary listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
