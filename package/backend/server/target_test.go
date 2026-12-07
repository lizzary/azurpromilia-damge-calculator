package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase7TargetCatalog(t *testing.T) {
	w := httptest.NewRecorder()
	New(catalog.New(), nil).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/catalog", nil))
	var view catalogView
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil || w.Code != http.StatusOK {
		t.Fatalf("catalog status %d, decode error %v", w.Code, err)
	}
	want := map[int]combat.TargetPanel{
		1:   {HP: 5140, Defense: 580, Toughness: 7000},
		10:  {HP: 23312, Defense: 632, Toughness: 7000},
		20:  {HP: 45216, Defense: 690, Toughness: 7000},
		30:  {HP: 77472, Defense: 747, Toughness: 7000},
		40:  {HP: 109492, Defense: 805, Toughness: 8857},
		50:  {HP: 266208, Defense: 862, Toughness: 10714},
		60:  {HP: 489664, Defense: 920, Toughness: 12571},
		70:  {HP: 1081188, Defense: 977, Toughness: 14429},
		80:  {HP: 1654192, Defense: 1035, Toughness: 16286},
		85:  {HP: 2511764, Defense: 1063, Toughness: 17214},
		90:  {HP: 3046376, Defense: 1092, Toughness: 18143},
		100: {HP: 4853364, Defense: 1150, Toughness: 20000},
	}
	if view.Target.Level != 90 || view.Target.Defense != 1092 || !maps.Equal(view.Target.Levels, want) {
		t.Fatalf("training dummy catalog = %+v", view.Target)
	}
}

func postTargetSimulation(h http.Handler, target string) *httptest.ResponseRecorder {
	body := `{"team":[{"id":"cathbelle","spirit":{"id":"demolitionking"}}],"actions":[{"action":"light"}]`
	if target != "" {
		body += `,"target":` + target
	}
	req := httptest.NewRequest(http.MethodPost, "/api/simulate", strings.NewReader(body+"}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestPhase7TargetModesAcrossRequests(t *testing.T) {
	h := New(catalog.New(), nil)
	simulate := func(t *testing.T, target string) combat.Result {
		t.Helper()
		w := postTargetSimulation(h, target)
		var result combat.Result
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK {
			t.Fatalf("simulation status %d: %s (%v)", w.Code, w.Body.String(), err)
		}
		return result
	}
	defaults := simulate(t, "").Target
	if defaults.Level != 90 || defaults.HPMode != "finite" || defaults.ToughnessMode != "finite" ||
		defaults.MaxHP != 3046376 || defaults.MaxToughness != 18143 || defaults.Defense != 1092 {
		t.Fatalf("default dummy = %+v", defaults)
	}
	base := simulate(t, `{"level":85}`)
	loss := base.Target.MaxToughness - base.Target.Toughness
	if loss <= 0 || base.TotalDamage <= 0 {
		t.Fatalf("expected the opening hit to damage both bars: %+v", base.Target)
	}
	for _, hp := range []string{"finite", "infinite"} {
		for _, stance := range []string{"finite", "infinite", "broken"} {
			t.Run(hp+"/"+stance, func(t *testing.T) {
				t.Parallel() // One handler and registry serve every combination.
				got := simulate(t, fmt.Sprintf(`{"level":85,"hpMode":%q,"toughnessMode":%q}`, hp, stance))
				state := got.Target
				if state.Level != 85 || state.Defense != 1063 || state.HPMode != hp ||
					state.ToughnessMode != stance || state.Broken != (stance == "broken") {
					t.Fatalf("unexpected target selection: %+v", state)
				}
				maxHP, maxStance := 2511764., 17214.
				if hp == "infinite" {
					maxHP = 999999999
				}
				if stance == "infinite" {
					maxStance = 999999999
				}
				wantDamage, wantStance := base.TotalDamage, maxStance-loss
				if stance == "broken" {
					wantDamage *= 1.5
					wantStance = 0
				}
				if state.MaxHP != maxHP || state.MaxToughness != maxStance ||
					math.Abs(got.TotalDamage-wantDamage) > 1e-8 || math.Abs(state.HP-(maxHP-wantDamage)) > 1e-6 ||
					math.Abs(state.Toughness-wantStance) > 1e-6 {
					t.Fatalf("after the first hit: damage %f, target %+v", got.TotalDamage, state)
				}
			})
		}
	}
}

func TestPhase7InvalidTarget(t *testing.T) {
	h := New(catalog.New(), nil)
	for _, options := range []string{`{"level":84}`, `{"level":-1}`, `{"hpMode":"broken"}`, `{"toughnessMode":"always"}`} {
		w := postTargetSimulation(h, options)
		var response struct{ Error string }
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || w.Code != http.StatusUnprocessableEntity || response.Error == "" {
			t.Fatalf("%s: status %d, body %s", options, w.Code, w.Body.String())
		}
	}
}
