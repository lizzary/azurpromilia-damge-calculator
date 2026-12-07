package catalog_test

import (
	"math"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestSencailingdieSkillLevelsAndPartnerElement(t *testing.T) {
	r := catalog.New()
	// 本地测试目录中另建一个风为副属性的搭档，避免依赖后续阶段的角色卡。
	secondary := r.Characters["xiaoyu"]
	secondary.Definition.ID = "secondary-wind"
	secondary.Definition.Element, secondary.Definition.SecondaryElement = "light", "wind"
	r.Characters[secondary.Definition.ID] = secondary

	for _, tc := range []struct {
		owner    string
		level    int
		strength float64
	}{
		{"xiaoyu", 1, .345}, {"xiaoyu", 2, .405}, {"xiaoyu", 3, .495},
		{"xiaoyu", 4, .585}, {"xiaoyu", 5, .645},
		{"secondary-wind", 5, .645}, {"maple", 5, 0},
	} {
		kibo := combat.Attachment{ID: "sencailingdie", Level: 90, Skills: map[string]int{"active": tc.level}}
		got, err := r.Simulate(combat.Request{
			Team:    []combat.Build{{ID: tc.owner, Kibo: &kibo}},
			Actions: []combat.Input{{Action: combat.Kibo}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var strength, attack float64
		for _, b := range got.Buffs {
			if b.Target != 0 {
				continue
			}
			switch b.Stat {
			case "strengthPct":
				strength += b.Amount
			case "attackPct":
				attack += b.Amount
			}
		}
		if math.Abs(strength-tc.strength) > 1e-9 || attack != .034 || got.TotalDamage != 0 || got.DurationMS != 0 {
			t.Errorf("%s lv%d: strength %g, attack %g, damage %g, time %d ms",
				tc.owner, tc.level, strength, attack, got.TotalDamage, got.DurationMS)
		}
	}
}

func TestSencailingdiePollenStacksRefreshAndExpire(t *testing.T) {
	req := combat.Request{Team: []combat.Build{{ID: "lily", Kibo: &combat.Attachment{ID: "sencailingdie", Level: 90}}}}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo}, combat.Input{Action: combat.Light})
	for range 6 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo}) // 500 ms，最后一次刷新已叠满的六层。
	}
	for range 60 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo}) // 30500 ms，上一组刚到期。
	got, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	pollen := map[int][]float64{}
	expiredPollen := map[int][]int{}
	var expiredWind []int
	for _, e := range got.Events {
		switch {
		case e.Action == combat.Kibo && (e.Kind == "damage" || e.Kind == "overload"):
			t.Fatalf("unexpected Kibo damage: %+v", e)
		case e.Kind == "buff" && e.Name == "活性磷粉":
			pollen[*e.Target] = append(pollen[*e.Target], e.Value)
		case e.Kind == "buffExpired" && e.Name == "活性磷粉":
			expiredPollen[*e.Target] = append(expiredPollen[*e.Target], e.TimeMS)
		case e.Kind == "buffExpired" && e.Name == "幻惑之风":
			expiredWind = append(expiredWind, e.TimeMS)
		}
	}
	want := []float64{.034, .068, .102, .136, .17, .204, .204, .034}
	if !slices.Equal(expiredWind, []int{16500}) {
		t.Errorf("expired wind %v", expiredWind)
	}
	for _, target := range []int{0, combat.KiboTarget(0)} {
		if !slices.EqualFunc(pollen[target], want, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) ||
			!slices.Equal(expiredPollen[target], []int{30500}) {
			t.Errorf("target %d: pollen %v, expired %v", target, pollen[target], expiredPollen[target])
		}
	}
}
