package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase42NonoDamage(t *testing.T) {
	// 90级、技能与装配1级。E、Q、派生重击享受音霸蛙的16%攻击；
	// Q耗一地印。满蓄命中后的普攻第一段和主动重击再享受15%攻击。
	const attack, strength = 583 + 53, 164.0
	const normal = attack*1.16*(2.10+7+1.95) + attack*1.31*(.20+1.95)
	const overload = attack * 1.16 * .40 * (1 + strength/100)
	const estimate = (normal*1.025 + overload) * .5 * (1 + strength/4000)
	req := combat.Request{
		Team:    []combat.Build{{ID: "nono", Kibo: &combat.Attachment{ID: "yinbawa"}, Spirit: &combat.Attachment{ID: "farmingtime"}}},
		Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Skill}, {Action: combat.Ultimate}, {Action: combat.Light}, {Action: combat.Light}, {Action: combat.Heavy}},
	}
	r, err := registryWithTargetDefense(950).Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("手算 %.2f，模拟 %.2f", estimate, r.TotalDamage)
	if r.DurationMS != 4500 || math.Abs(r.TotalDamage-estimate) > .01 || r.Marks["earth"] != 0 {
		t.Fatalf("轴长 %d ms，总伤 %.2f，期望 %.2f，印记 %v", r.DurationMS, r.TotalDamage, estimate, r.Marks)
	}
}

func TestPhase42NonoKiboPreservesSkillFollowUp(t *testing.T) {
	r, err := catalog.New().Simulate(combat.Request{
		Team:    []combat.Build{{ID: "nono", Kibo: &combat.Attachment{ID: "yinbawa"}}},
		Actions: []combat.Input{{Action: combat.Skill}, {Action: combat.Kibo}, {Action: combat.Light}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range r.Events {
		if e.Kind == "action" && e.Action == combat.Light && e.EffectiveAction() == combat.Heavy && e.TimeMS == 2000 && r.Marks["earth"] == 0 {
			return
		}
	}
	t.Fatal("穿插奇波后应在第 2 秒以满蓄重击消耗地印")
}
