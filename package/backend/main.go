package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"azurpromilia/catalog"
	"azurpromilia/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	frontend := filepath.Join(filepath.Dir(exe), "frontend")
	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(catalog.New(), os.DirFS(frontend)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("listening on %s (frontend: %s)", *addr, frontend)
	log.Fatal(srv.ListenAndServe())
}
