package senfufu_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestThornsConsumeWoodMarkBeforeSelfBuff(t *testing.T) {
	result, err := catalog.New().Simulate(combat.Request{
		Team: []combat.Build{{ID: "maple", Kibo: &combat.Attachment{ID: "senfufu"}}},
		Actions: []combat.Input{
			{Action: combat.Kibo}, {Action: combat.Ultimate}, {Action: combat.Kibo}, {Action: combat.Kibo},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var procs int
	for _, e := range result.Events {
		if e.Kind == "buff" && e.Name == "暴击伤害提高·大" {
			procs++
			if e.TimeMS != 1000 || *e.Target != combat.KiboTarget(0) || e.Stat != "critDamage" || e.Value != .16 {
				t.Fatalf("unexpected thorn buff: %+v", e)
			}
		}
	}
	if procs != 1 || result.Marks["wood"] != 0 || result.Marks["light"] != 2 {
		t.Fatalf("thorn buffs = %d, marks = %v", procs, result.Marks)
	}
}
