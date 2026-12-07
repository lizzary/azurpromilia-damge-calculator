package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase42SymphoriaTeraraMittyDamage(t *testing.T) {
	// 先按一级技能、90 级面板与木桩 1/2 防御系数手算各段，再运行模拟。
	// 西芙莉雅：攻击 711×1.16，强度359。普攻两轮2.22、两重1.46、绽放0.8、Q 2.0、
	// 露米六轮0.72；两次风超限均受风息的18%加成。
	// 忒拉拉：攻击657×1.16，消耗火印前加攻另加0.5%。E 1.44、派生3.6、Q 2.1、派生3.6；
	// 火风超限各0.4，灼烧两次各0.1。Q后的灼烧与派生受20%强度加成。
	// 米蒂：攻击622×1.16，E后攻击622×1.314。直击2.1、4.2、3.55、0.3、0.6；
	// 三球合计2.88，其中一半享受Q的雷伤加成。暴击按持有0→1→2→5枚雷印分别计算。
	for _, tc := range []struct {
		id, spirit string
		actions    []combat.Action
		duration   int
		estimate   float64
	}{
		{"symphoria", "farmingtime", []combat.Action{combat.Light, combat.Light, combat.Light, combat.Light, combat.Light, combat.Light, combat.Heavy, combat.Heavy, combat.Ultimate}, 6000, 5263.70},
		{"terara", "farmingtime", []combat.Action{combat.Skill, combat.Heavy, combat.Ultimate, combat.Heavy}, 4000, 6583.51},
		{"mitty", "futurestar", []combat.Action{combat.Skill, combat.Heavy, combat.Ultimate, combat.Light, combat.Light}, 4000, 6734.05},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := combat.Request{Team: []combat.Build{{ID: tc.id, Kibo: &combat.Attachment{ID: "yinbawa"}, Spirit: &combat.Attachment{ID: tc.spirit}}}, Actions: []combat.Input{{Action: combat.Kibo}}}
			for _, action := range tc.actions {
				req.Actions = append(req.Actions, combat.Input{Action: action})
			}
			result, err := registryWithTargetDefense(950).Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(result.TotalDamage-tc.estimate) > .01 || result.DurationMS != tc.duration {
				t.Fatalf("模拟 %.2f，手算 %.2f，时长 %d ms", result.TotalDamage, tc.estimate, result.DurationMS)
			}
			t.Logf("手算 %.2f，模拟 %.2f，偏差 %+.5f%%", tc.estimate, result.TotalDamage, 100*(result.TotalDamage/tc.estimate-1))
		})
	}
}

func TestPhase42MittySwitchTransfersBuffsAndKeepsOrbs(t *testing.T) {
	to := 1
	res, err := catalog.New().Simulate(combat.Request{
		Team:    []combat.Build{{ID: "mitty"}, {ID: "terara"}},
		Actions: []combat.Input{{Action: combat.Skill}, {Action: combat.Heavy}, {Action: combat.Ultimate}, {Action: combat.Switch, Slot: &to}},
	})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, b := range res.Buffs {
		want, ok := map[string]int{"破穹之翼": 25000, "雷电强袭": 27000}[b.ID]
		if ok {
			if b.Target != 1 || b.EndMS != want {
				t.Fatal(b)
			}
			seen[b.ID] = true
		}
	}
	pulses := 0
	for _, e := range res.Events {
		if e.Kind == "damage" && e.Name == "闪电球" {
			if e.Slot != 0 || e.Action != combat.Heavy {
				t.Fatal(e)
			}
			pulses++
		}
	}
	if len(seen) != 2 || pulses != 12 || res.DurationMS != 4000 {
		t.Fatalf("继承 %v，放电 %d，轴长 %d", seen, pulses, res.DurationMS)
	}
}
