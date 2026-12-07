package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase7DestroyerUltimatesConsumeMarksForExtraBreak(t *testing.T) {
	for _, tc := range []struct {
		id          string
		base, extra float64
	}{
		{"abby", 12 * .184, 2.4356 - .184},
		{"cathbelle", 8 * .2175, 1.2293 - .2175},
		{"faridah", 8 * .25, 1.7321 - .25},
		// E 获得一枚地印。Q 本体获得持有加成，引爆时改由地超限提供破架易伤。
		{"nono", 8 * .2145 * 1.006, (3.0931 - .2145) * 1.20},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := combat.Request{
				Team:    []combat.Build{{ID: tc.id}},
				Target:  combat.TargetOptions{ToughnessMode: "infinite"},
				Actions: []combat.Input{{Action: combat.Skill}, {Action: combat.Ultimate}},
			}
			res, err := catalog.New().Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			var base, extra float64
			for _, hit := range res.Events {
				if hit.Action != combat.Ultimate {
					continue
				}
				switch hit.Kind {
				case "damage":
					base += hit.ToughnessLoss
				case "overload":
					extra += hit.ToughnessLoss
				}
			}
			if math.Abs(base-770*tc.base) > .001 || math.Abs(extra-770*tc.extra) > .001 {
				t.Fatalf("stance damage: base %.2f, mark proc %.2f; want %.2f + %.2f", base, extra, 770*tc.base, 770*tc.extra)
			}
		})
	}
}

func TestPhase7CharacterBreakPower(t *testing.T) {
	for id, ch := range catalog.New().Characters {
		want := 375.
		switch id {
		case "abby", "cathbelle", "faridah", "nono":
			want = 770
		case "peipei", "ruby", "shalle":
			want = 560
		}
		for level, stats := range ch.Definition.Levels {
			if stats.BreakPower != want {
				t.Errorf("%s Lv.%d breakPower = %v, want %v", id, level, stats.BreakPower, want)
			}
		}
	}
}

func TestPhase7BreakOnHitTriggersOnce(t *testing.T) {
	for _, tc := range []struct {
		id, effect string
		opener     combat.Action
		amount     float64
		target     int
	}{
		{"cathbelle", "逐客令·破架", combat.Ultimate, .17, combat.Team},
		{"faridah", "烙印·易伤", combat.Skill, .15, combat.Enemy},
	} {
		t.Run(tc.id, func(t *testing.T) {
			reg := catalog.New()
			reg.Dummy.Levels = map[int]combat.TargetPanel{90: {HP: 1000000, Defense: 1092, Toughness: 1}}
			req := combat.Request{
				Team:    []combat.Build{{ID: tc.id, Skills: map[string]int{"ultimate": 2}}},
				Actions: []combat.Input{{Action: tc.opener}, {Action: combat.Light}},
			}
			for _, mode := range []string{"finite", "infinite", "broken"} {
				req.Target.ToughnessMode = mode
				res, err := reg.Simulate(req)
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, event := range res.Events {
					if event.Kind == "buff" && event.Name == tc.effect {
						count++
						if event.TimeMS != 1000 || event.Value != tc.amount || event.DurationMS != 15000 || event.Target == nil || *event.Target != tc.target {
							t.Fatalf("unexpected %s on %s: %+v", tc.effect, mode, event)
						}
					}
				}
				if mode == "finite" && count != 1 || mode != "finite" && count != 0 {
					t.Errorf("%s triggered %d times on %s", tc.effect, count, mode)
				}
			}
		})
	}
}

func TestPhase7CathbelleBreakWindowAfterSwitch(t *testing.T) {
	slot := 1
	req := combat.Request{
		Team:    []combat.Build{{ID: "cathbelle"}, {ID: "faridah"}},
		Actions: []combat.Input{{Action: combat.Ultimate}, {Action: combat.Switch, Slot: &slot}},
	}
	reg := catalog.New()
	// 逐客令本体削韧 1339.8，法兰塔的入场使剩余韧性归零。
	reg.Dummy.Levels = map[int]combat.TargetPanel{90: {HP: 1000000, Defense: 1092, Toughness: 1800}}
	res, err := reg.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range res.Events {
		if e.Kind == "buff" && e.Name == "逐客令·破架" && e.TimeMS == 2000 && e.Slot == 0 && e.Target != nil && *e.Target == combat.Team {
			return
		}
	}
	t.Fatal("teammate broke stance within the off-field ultimate window without granting team attack")
}
