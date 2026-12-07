package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// 预先用 90 级木桩的 1/2 防御乘数和装备后的角色面板手算。
// 具体分段和属性乘区见开发维护文档，允许四舍五入到个位数的误差。
func TestPhase41MorwynShalleFaridahDamage(t *testing.T) {
	for _, tc := range []struct {
		id, kibo, spirit string
		actions          []combat.Action
		seconds          float64
		estimate         float64
		lastMove         string
	}{
		{"morwyn", "yinbawa", "flowerdance", []combat.Action{combat.Skill, combat.Light, combat.Light, combat.Light, combat.Ultimate}, 4, 9986, "绽华章之舞"},
		{"shalle", "tuotuolong", "farmingtime", []combat.Action{combat.Skill, combat.Ultimate, combat.Heavy, combat.Light, combat.Light}, 4, 21006, "流水贯石·第6段"},
		{"faridah", "sencailingdie", "farmingtime", []combat.Action{combat.Skill, combat.Light, combat.Light, combat.Light, combat.Ultimate}, 3.5, 8599, "风暴再临"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			actions := []combat.Input{{Action: combat.Kibo}}
			for _, action := range tc.actions {
				actions = append(actions, combat.Input{Action: action})
			}
			result, err := registryWithTargetDefense(950).Simulate(combat.Request{
				Team:    []combat.Build{{ID: tc.id, Kibo: &combat.Attachment{ID: tc.kibo}, Spirit: &combat.Attachment{ID: tc.spirit}}},
				Actions: actions,
			})
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(result.TotalDamage-tc.estimate) > 1 || result.DurationMS != int(1000*tc.seconds) {
				t.Fatalf("模拟 %.2f，手算 %.0f；轴长 %d ms", result.TotalDamage, tc.estimate, result.DurationMS)
			}
			last := ""
			for _, e := range result.Events {
				if e.Kind == "action" {
					last = e.Name
				}
			}
			if last != tc.lastMove {
				t.Fatalf("末招 %q，期望 %q", last, tc.lastMove)
			}
			t.Logf("手算 %.0f，模拟 %.2f，偏差 %+.4f%%", tc.estimate, result.TotalDamage, 100*(result.TotalDamage/tc.estimate-1))
		})
	}
}

func TestMorwynChargesAndDerivedFourthStage(t *testing.T) {
	r := catalog.New()
	req := combat.Request{Team: []combat.Build{{ID: "morwyn"}}, Actions: []combat.Input{{Action: combat.Skill}, {Action: combat.Skill}}}
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Available[combat.Skill]; got.Ready || got.RemainingMS != 14000 {
		t.Fatal(got)
	}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Ultimate}, combat.Input{Action: combat.Skill}, combat.Input{Action: combat.Kibo}, combat.Input{Action: combat.Light}, combat.Input{Action: combat.Light})
	result, err = r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	last := result.Events[len(result.Events)-1]
	if last.Name != "哈库茵剑舞·第4段" || !result.Available[combat.Skill].Ready {
		t.Fatal(last, result.Available)
	}
}

func TestShalleJavelinNeedsTwoSameElementMarks(t *testing.T) {
	var baseline float64
	for casts := 0; casts <= 2; casts++ {
		req := combat.Request{Team: []combat.Build{{ID: "shalle", Kibo: &combat.Attachment{ID: "tuotuolong"}}}}
		for range casts {
			req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo})
		}
		req.Actions = append(req.Actions, combat.Input{Action: combat.Skill}, combat.Input{Action: combat.Heavy}, combat.Input{Action: combat.Heavy})
		result, err := catalog.New().Simulate(req)
		if err != nil {
			t.Fatal(err)
		}
		// 两次重击都享受相同面板，以二者之比消去驮驮龙的队伍加攻。
		var thrown, ordinary float64
		for _, e := range result.Events {
			if e.Kind != "damage" {
				continue
			}
			switch e.Name {
			case "流水贯石·投枪":
				thrown += e.Value
			case "流水贯石·重击":
				ordinary += e.Value
			}
		}
		if ordinary == 0 || thrown == 0 || result.Marks["light"] != casts {
			t.Fatal(result)
		}
		ratio := thrown / ordinary
		if casts == 0 {
			baseline = ratio
		}
		want := 3.5
		if casts == 2 {
			want = 4 * baseline
		}
		if math.Abs(ratio-want) > 1e-8 {
			t.Errorf("%d 枚光印，投枪/普通重击 = %.3f，期望 %.3f", casts, ratio, want)
		}
	}
}

func TestFaridahUltimateRequiresTwoMatchingMarks(t *testing.T) {
	// 单枚风印不能触发大招超限；E 可以给两枚，同属性合并为一次 80% 超限。
	for _, tc := range []struct {
		first    combat.Action
		consumed int
	}{{combat.Kibo, 0}, {combat.Skill, 2}} {
		result, err := catalog.New().Simulate(combat.Request{
			Team:    []combat.Build{{ID: "faridah", Kibo: &combat.Attachment{ID: "yinbawa"}}},
			Actions: []combat.Input{{Action: tc.first}, {Action: combat.Ultimate}},
		})
		if err != nil {
			t.Fatal(err)
		}
		marks, hits := 0, 0
		for _, e := range result.Events {
			if e.Kind == "markConsumed" {
				marks += int(e.Value)
			}
			if e.Kind == "overload" && e.Action == combat.Ultimate {
				hits++
			}
		}
		if marks != tc.consumed || hits != tc.consumed/2 {
			t.Fatalf("消印 %d，超限 %d", marks, hits)
		}
	}
}
