package server

import (
	"encoding/json"
	"io/fs"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"azurpromilia/catalog"
	"azurpromilia/characters/lily"
	"azurpromilia/combat"
)

func testHandler(files fs.FS) http.Handler {
	r := combat.Registry{Characters: map[string]combat.Character{"lily": lily.Character},
		Dummy: combat.Target{Name: "训练木桩", Level: 90, Defense: 950}}
	return New(r, files)
}

func TestBuiltInSpiritCatalogAndSelections(t *testing.T) {
	h := New(catalog.New(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var view catalogView
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	gold := []string{
		"accumulation", "arrowedge", "bluesky", "catchsparkle", "chargetime", "cleanup", "demolitionking",
		"dreampledge", "flowerdance", "forestball", "fullswing", "impatience", "kitchensecret", "moonritual",
		"nightlonging", "nightowl", "onslaughtduel", "rebirth", "spiritcall", "surgingwaves", "training",
	}
	if w.Code != http.StatusOK {
		t.Fatalf("catalog status %d", w.Code)
	}
	var goldIDs, purpleIDs []string
	for _, entry := range view.Spirits {
		switch entry.Rarity {
		case "金色":
			goldIDs = append(goldIDs, entry.ID)
		case "紫色":
			purpleIDs = append(purpleIDs, entry.ID)
		}
		if len(entry.Parameters) == 0 ||
			len(entry.Tunings) != 1 || entry.Tunings[0] != 0 {
			t.Fatalf("incomplete catalog entry: %+v", entry)
		}
		for _, level := range []int{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100} {
			stats := entry.Levels[level]
			if stats.HP <= 0 || stats.Attack <= 0 || stats.Defense <= 0 {
				t.Errorf("%s missing level %d", entry.ID, level)
			}
		}
	}
	purple := []string{
		"calmday", "carefulbudget", "climbingcub", "companionship", "desserttime", "dulutraining",
		"edible", "eveningmemory", "farmingtime", "flighttest", "futurestar", "herbharvest",
		"homecoming", "huntingstance", "juicestone", "kungfu", "maidrest", "morefirepower",
		"painless", "paperwishes", "peachletter", "prankprelude", "runawayflight", "secretwatch",
		"sleepbaby", "spearoath", "starseed", "starwill", "tugofwar", "waitfordinner",
		"whogoesthere", "windwish", "wovenwarmth",
	}
	if !slices.Equal(goldIDs, gold) || !slices.Equal(purpleIDs, purple) {
		t.Fatalf("unexpected spirit IDs: gold %v, purple %v", goldIDs, purpleIDs)
	}
	for _, tc := range []struct {
		spirit string
		status int
	}{
		{`{"id":"flowerdance"}`, 200},
		{`{"id":"surgingwaves","level":90}`, 200},
		{`{"id":"cleanup","level":5}`, 422},
		{`{"id":"futurestar","level":100,"tuning":0}`, 200},
		{`{"id":"farmingtime","level":17}`, 422},
		{`{"id":"peachletter","level":100}`, 200},
		{`{"id":"peachletter","tuning":1}`, 422},
		{`{"id":"flowerdance","tuning":1}`, 422},
	} {
		req := httptest.NewRequest("POST", "/api/simulate", strings.NewReader(
			`{"team":[{"id":"xiaoyu","spirit":`+tc.spirit+`}],"actions":[{"action":"skill"}]}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("spirit %s: got %d, want %d: %s", tc.spirit, w.Code, tc.status, w.Body.String())
		}
	}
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

func TestPhase4CharactersInHTTPCatalog(t *testing.T) {
	w := httptest.NewRecorder()
	New(catalog.New(), nil).ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var catalog catalogView
	if err := json.Unmarshal(w.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"peipei": "佩佩", "lanxiangzi": "兰香子", "ruby": "红宝石",
		"metsa": "米砂", "abby": "阿比", "luruka": "璐璐卡",
		"morwyn": "末音", "shalle": "夏儿", "faridah": "法兰塔",
		"cathbelle": "姬瑟贝露", "hanyouyou": "寒悠悠", "pengpeng": "芃芃",
		"symphoria": "西芙莉雅", "terara": "忒拉拉", "mitty": "米蒂",
		"kataru": "卡塔露", "anais": "艾妮丝", "starborn": "星临者", "nono": "诺诺",
	}
	for _, card := range catalog.Characters {
		name, ok := want[card.ID]
		if !ok {
			continue
		}
		delete(want, card.ID)
		if card.Name != name || card.Element == "" || card.Role == "" || !slices.Equal(card.Tunings, []int{0}) {
			t.Errorf("%s: incomplete character identity", card.ID)
		}
		for _, level := range []int{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100} {
			if _, ok := card.Levels[level]; !ok {
				t.Errorf("%s: missing panel at level %d", card.ID, level)
			}
		}
		for _, key := range []string{"light", "skill", "ultimate"} {
			if len(card.Skills[key]) != 12 {
				t.Errorf("%s: incomplete %s progression", card.ID, key)
			}
		}
	}
	if len(want) != 0 {
		t.Fatalf("characters missing from /api/catalog: %v", want)
	}
}

func TestSimulateSharedPursuitAcrossCharacters(t *testing.T) {
	// Faridah spends two wind marks with her ultimate. Abby returns with her
	// entry skill and spends the party's two water marks on her derived heavy.
	body := `{
		"team":[
			{"id":"abby","skills":{"light":12},"spirit":{"id":"farmingtime"},"kibo":{"id":"yinbawa"}},
			{"id":"faridah","skills":{"ultimate":12},"spirit":{"id":"farmingtime"},"kibo":{"id":"sencailingdie"}}
		],
		"actions":[{"action":"skill"},{"action":"switch","slot":1},{"action":"kibo"},
			{"action":"skill"},{"action":"ultimate"},{"action":"switch","slot":0},{"action":"heavy"}]
	}`
	req := httptest.NewRequest("POST", "/api/simulate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	New(catalog.New(), nil).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}
	var result combat.Result
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.DurationMS != 6000 || result.Marks["wind"] != 0 || result.Marks["water"] != 0 {
		t.Fatalf("duration %d, remaining marks %v", result.DurationMS, result.Marks)
	}
	for _, b := range result.Buffs {
		if b.Target == combat.Enemy && b.ID == "趁胜追击" && math.Abs(b.Amount-.4) < 1e-9 {
			return
		}
	}
	t.Fatalf("four shared stacks missing: %+v", result.Buffs)
}

func TestBuiltInKiboCatalogAndSelections(t *testing.T) {
	h := New(catalog.New(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var view catalogView
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	ids := []string{
		"amaerdiya", "biyulinglong", "dianjutang", "fengyishijiu", "heibaiwuan",
		"jingjingying", "juedouxi", "keruixia", "kukuerke", "leiguanmao",
		"liaoyanchilong", "lierankuangsha", "liuguangjinmiexingmiao", "liyahu", "luoxingmao",
		"luoyilai", "menghuajiuwei", "mokongqiu", "qieyingzhiyi", "rongxinbulini",
		"sanjiaoxi", "sencailingdie", "senfufu", "sirong", "suibingtu",
		"tiezongbazhu", "tingyushou", "tuotuolong", "xingyunyiou", "yanzongbazhu",
		"yinbawa", "zuanshanxi",
	}
	if w.Code != http.StatusOK || len(view.Kibo) != len(ids) {
		t.Fatalf("catalog status %d, Kibo count %d", w.Code, len(view.Kibo))
	}
	for i, entry := range view.Kibo {
		if entry.ID != ids[i] || !slices.Equal(entry.SourceStages, []int{0, 1, 2, 3, 4, 5}) ||
			len(entry.Skills) == 0 || len(entry.Levels) != 11 {
			t.Fatalf("incomplete Kibo catalog entry: %+v", entry)
		}
		for _, level := range []int{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100} {
			if entry.Levels[level].Attack != combat.Missing {
				t.Errorf("%s level %d: expected missing Kibo attack", entry.ID, level)
			}
		}
		for key, values := range entry.Skills {
			if len(values) != 5 || entry.SkillGroups[key] != "active" {
				t.Errorf("%s: invalid active skill table %q", entry.ID, key)
			}
		}
	}
	for _, tc := range []struct {
		kibo        string
		status      int
		attackBonus float64
	}{
		{`{"id":"tuotuolong"}`, 200, .138},
		{`{"id":"tuotuolong","sourceStage":4}`, 200, .234},
		{`{"id":"tuotuolong","level":100,"sourceStage":5,"skills":{"active":2}}`, 200, .162},
		{`{"id":"tuotuolong","level":19}`, 422, 0},
		{`{"id":"tuotuolong","sourceStage":6}`, 422, 0},
		{`{"id":"tuotuolong","skills":{"active":6}}`, 422, 0},
	} {
		req := httptest.NewRequest("POST", "/api/simulate", strings.NewReader(
			`{"team":[{"id":"maple","kibo":`+tc.kibo+`}],"actions":[{"action":"kibo"}]}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("%s: status %d, body %s", tc.kibo, w.Code, w.Body.String())
		}
		if tc.status == http.StatusOK {
			var got combat.Result
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(got.Buffs, func(b combat.BuffState) bool {
				return b.ID == "震地回响" && math.Abs(b.Amount-tc.attackBonus) <= 1e-9
			}) {
				t.Errorf("%s: unexpected buffs %+v", tc.kibo, got.Buffs)
			}
		}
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
				if result.DurationMS != 2000 || result.TotalDamage <= 0 || result.Available[combat.Ultimate].Ready ||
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
