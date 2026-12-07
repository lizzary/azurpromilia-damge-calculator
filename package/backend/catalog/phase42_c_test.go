package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase42KataruAnaisStarbornDamage(t *testing.T) {
	// 先按一级文案和装配后的 90 级面板逐段计算，保留两位小数。
	// 卡塔露 Q/E 的 875% 取防御162；超限与反击取攻击603×1.034。
	// 艾妮丝 E 吃13.8%队攻，后续再加8%；Q的40%光超限再享受22%增伤，30%真伤按当时攻击结算。
	// 星临者 E 吃16%队攻，后续再加5.4%；辉映把木桩有效防御降至855。
	for _, tc := range []struct {
		id, kibo, spirit string
		actions          []combat.Action
		ms               int
		want             float64
	}{
		{"kataru", "sencailingdie", "farmingtime", []combat.Action{combat.Ultimate, combat.Skill, combat.Heavy}, 5000, 1490.87},
		{"anais", "tuotuolong", "farmingtime", []combat.Action{combat.Skill, combat.Ultimate, combat.Light, combat.Light, combat.Light, combat.Heavy}, 4500, 4051.30},
		{"starborn", "yinbawa", "futurestar", []combat.Action{combat.Skill, combat.Light, combat.Light, combat.Light, combat.Heavy, combat.Light, combat.Ultimate}, 5000, 3629.54},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := combat.Request{Team: []combat.Build{{ID: tc.id, Kibo: &combat.Attachment{ID: tc.kibo}, Spirit: &combat.Attachment{ID: tc.spirit}}}, Actions: []combat.Input{{Action: combat.Kibo}}}
			for _, act := range tc.actions {
				req.Actions = append(req.Actions, combat.Input{Action: act})
			}
			got, err := registryWithTargetDefense(950).Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.TotalDamage-tc.want) > .01 || got.DurationMS != tc.ms {
				t.Fatalf("手算 %.2f，模拟 %.2f，轴长 %d ms", tc.want, got.TotalDamage, got.DurationMS)
			}
			t.Logf("手算 %.2f，模拟 %.2f，偏差 %+.5f%%", tc.want, got.TotalDamage, 100*(got.TotalDamage/tc.want-1))
		})
	}
}

func TestKataruTransfersShieldsAndReducesSkillCooldown(t *testing.T) {
	one, zero := 1, 0
	team := []combat.Build{{ID: "kataru"}, {ID: "starborn"}}
	actions := []combat.Input{{Action: combat.Skill}, {Action: combat.Heavy}, {Action: combat.Ultimate}, {Action: combat.Switch, Slot: &one}, {Action: combat.Switch, Slot: &zero}}
	got, err := catalog.New().Simulate(combat.Request{Team: team, Actions: actions})
	if err != nil {
		t.Fatal(err)
	}
	// E 在1秒命中，4秒首次获盾，5秒第二面盾仍在星赐间隔内。
	if got.Available[combat.Skill].RemainingMS != 19000 {
		t.Fatal(got.Available)
	}
	seen := map[string]bool{}
	for _, b := range got.Buffs {
		if b.ID == "坚盾乱打·护盾" || b.ID == "弯角的意志·护盾" || b.ID == "不屈者" {
			if b.Target != 0 || seen[b.ID] {
				t.Fatal(b)
			}
			seen[b.ID] = true
		}
	}
	if len(seen) != 3 {
		t.Fatal(got.Buffs)
	}
	if got.Marks["earth"] != 3 {
		t.Fatal(got.Marks)
	}
}

func TestAnaisHealsOnBenchUntilTwentiethSecond(t *testing.T) {
	one := 1
	req := combat.Request{Team: []combat.Build{{ID: "anais"}, {ID: "starborn"}}, Actions: []combat.Input{{Action: combat.Ultimate}, {Action: combat.Switch, Slot: &one}}}
	for range 22 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Heavy})
	}
	got, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	ticks := 0
	for _, e := range got.Events {
		if e.Kind == "heal" && e.Name == "治疗时间到" {
			ticks++
			if e.TimeMS != 1000+2000*ticks || e.Slot != 0 || math.Abs(e.Value-3315*.02) > .001 {
				t.Fatal(e)
			}
		}
	}
	if ticks != 10 {
		t.Fatalf("治疗跳数 %d", ticks)
	}
}

func TestStarbornCopiesLastMarkEvenAtCap(t *testing.T) {
	req := combat.Request{Team: []combat.Build{{ID: "starborn", Kibo: &combat.Attachment{ID: "tuotuolong"}}}}
	for range 5 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo})
	}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Skill}, combat.Input{Action: combat.Ultimate})
	got, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Marks["light"] != 5 || got.Marks["fire"] != 2 {
		t.Fatal(got.Marks)
	}
}
