// Package server serves the read-only card catalog, simulator, and built React app.
package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"

	"azurpromilia/combat"
)

const maxRequestBytes = 256 << 10

type catalogEntry struct {
	combat.Definition
	Tunings      []int  `json:"tunings"`
	Stars        []int  `json:"stars,omitempty"`
	SourceStages []int  `json:"sourceStages,omitempty"`
	Rarity       string `json:"rarity,omitempty"`
	Set          string `json:"set,omitempty"`
}

type catalogView struct {
	Missing    float64        `json:"missing"`
	Target     combat.Target  `json:"target"`
	Characters []catalogEntry `json:"characters"`
	Kibo       []catalogEntry `json:"kibo"`
	Items      []catalogEntry `json:"items"`
	Spirits    []catalogEntry `json:"spirits"`
}

func byID(a, b catalogEntry) int { return strings.Compare(a.ID, b.ID) }

func newCatalog(r combat.Registry) catalogView {
	view := catalogView{Missing: combat.Missing, Target: r.Dummy, Characters: make([]catalogEntry, 0, len(r.Characters))}
	for _, c := range r.Characters {
		view.Characters = append(view.Characters, catalogEntry{Definition: c.Definition, Tunings: []int{0}})
	}
	slices.SortFunc(view.Characters, byID)
	entries := func(category combat.Category) []catalogEntry {
		list := make([]catalogEntry, 0, len(r.Accessories[category]))
		for _, a := range r.Accessories[category] {
			tunings := a.Tunings
			if len(tunings) == 0 {
				tunings = []int{0}
			}
			list = append(list, catalogEntry{Definition: a.Definition, Tunings: tunings, Stars: a.Stars,
				SourceStages: a.SourceStages, Rarity: a.Rarity, Set: a.Set})
		}
		slices.SortFunc(list, byID)
		return list
	}
	view.Kibo, view.Items, view.Spirits = entries(combat.Kibos), entries(combat.Items), entries(combat.Spirits)
	return view
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method || method == http.MethodGet && r.Method == http.MethodHead {
		return true
	}
	allow := method
	if method == http.MethodGet {
		allow += ", HEAD"
	}
	w.Header().Set("Allow", allow)
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	return false
}

func simulate(registry combat.Registry, w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "expected Content-Type application/json")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds 256 KiB")
		} else {
			writeError(w, http.StatusBadRequest, "could not read request body")
		}
		return
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	var req *combat.Request
	if err := d.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req == nil || d.Decode(new(json.RawMessage)) != io.EOF {
		writeError(w, http.StatusBadRequest, "expected a single JSON object")
		return
	}
	result, err := registry.Simulate(*req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// New binds an immutable registry to a static build directory. The API also
// works without a frontend build (or with a nil filesystem in an API-only test).
func New(registry combat.Registry, frontend fs.FS) http.Handler {
	view := newCatalog(registry)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/catalog", func(w http.ResponseWriter, r *http.Request) {
		if requireMethod(w, r, http.MethodGet) {
			writeJSON(w, http.StatusOK, view)
		}
	})
	mux.HandleFunc("/api/simulate", func(w http.ResponseWriter, r *http.Request) { simulate(registry, w, r) })
	apiNotFound := func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "unknown API endpoint")
	}
	mux.HandleFunc("/api", apiNotFound)
	mux.HandleFunc("/api/", apiNotFound)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		name := strings.Trim(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if frontend == nil || !fs.ValidPath(name) || strings.Contains(name, `\`) {
			http.NotFound(w, r)
			return
		}
		if info, err := fs.Stat(frontend, name); err == nil && info.Mode().IsRegular() {
			http.ServeFileFS(w, r, frontend, name)
			return
		}
		// Extensionless routes belong to React; missing bundled assets stay 404s.
		if path.Ext(name) == "" {
			http.ServeFileFS(w, r, frontend, "index.html")
			return
		}
		http.NotFound(w, r)
	})
	return mux
}
