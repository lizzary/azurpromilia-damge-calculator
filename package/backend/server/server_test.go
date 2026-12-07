package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"azurpromilia/characters/lily"
	"azurpromilia/combat"
)

func testHandler(files fs.FS) http.Handler {
	r := combat.Registry{Characters: map[string]combat.Character{"lily": lily.Character},
		Dummy: combat.Target{Name: "训练木桩", Level: 90, Defense: 950}}
	return New(r, files)
}

func TestCatalog(t *testing.T) {
	w := httptest.NewRecorder()
	testHandler(nil).ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var catalog catalogView
	if err := json.Unmarshal(w.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || catalog.Missing != combat.Missing || catalog.Target.Level != 90 ||
		len(catalog.Characters) != 1 || catalog.Characters[0].Levels[90].Attack != 558 ||
		len(catalog.Characters[0].Skills["light"]) != 12 || catalog.Kibo == nil ||
		catalog.Items == nil || catalog.Spirits == nil {
		t.Fatalf("unexpected catalog: %s", w.Body.String())
	}
}

func TestSimulate(t *testing.T) {
	h := testHandler(nil)
	valid := `{"team":[{"id":"lily","skills":{"skill":3}}],"actions":[{"action":"skill"},{"action":"ultimate"}]}`
	tests := []struct {
		name, method, media, body string
		status                    int
	}{
		{"valid", "POST", "application/json; charset=utf-8", valid, 200},
		{"wrong method", "GET", "", "", 405},
		{"unsupported media", "POST", "text/plain", valid, 415},
		{"malformed json", "POST", "application/json", "{", 400},
		{"trailing data", "POST", "application/json", valid + "{}", 400},
		{"null object", "POST", "application/json", "null", 400},
		{"unknown nested property", "POST", "application/json", `{"team":[{"id":"lily","attack":999}]}`, 400},
		{"invalid loadout", "POST", "application/json", `{"team":[{"id":"unknown"}]}`, 422},
		{"invalid timeline", "POST", "application/json", `{"team":[{"id":"lily"}],"actions":[{"action":"skill"},{"action":"skill"}]}`, 422},
		{"oversized", "POST", "application/json", strings.Repeat(" ", maxRequestBytes) + valid, 413},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/simulate", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.media)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status %d, body %s", w.Code, w.Body.String())
			}
			if w.Code == 200 {
				var result combat.Result
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if result.DurationMS != 500 || result.TotalDamage <= 0 || result.Available[combat.Ultimate].Ready ||
					result.Marks["wind"] == 0 {
					t.Errorf("unexpected simulation: %+v", result)
				}
			} else {
				var response struct{ Error string }
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Error == "" {
					t.Error("missing JSON error")
				}
			}
		})
	}
}

func TestFrontendFallback(t *testing.T) {
	files := fstest.MapFS{
		"index.html":      {Data: []byte("react app")},
		"assets/index.js": {Data: []byte("example bundle")},
	}
	h := testHandler(files)
	for _, tc := range []struct {
		url    string
		status int
		body   string
	}{
		{"/", 200, "react app"}, {"/team/builder", 200, "react app"},
		{"/assets/index.js", 200, "example bundle"}, {"/assets/missing.js", 404, ""},
		{"/api/unknown", 404, "unknown API endpoint"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("GET %s: %d %q", tc.url, w.Code, w.Body.String())
		}
	}
}
