package dianjutang_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestThunderMarksChargeAndFeedChainsaw(t *testing.T) {
	second := 1
	req := combat.Request{
		Team: []combat.Build{
			{ID: "ruby", Kibo: &combat.Attachment{ID: "tingyushou"}},
			{ID: "xiaoyu", Kibo: &combat.Attachment{ID: "dianjutang"}},
		},
		Actions: []combat.Input{
			{Action: combat.Kibo}, {Action: combat.Kibo}, {Action: combat.Kibo}, {Action: combat.Kibo},
			{Action: combat.Switch, Slot: &second}, {Action: combat.Kibo},
		},
	}
	result, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marks["thunder"] != 3 {
		t.Fatalf("expected three thunder marks left after the chainsaw cast, got %v", result.Marks)
	}
	for _, event := range result.Events {
		if event.Action == combat.Kibo && (event.Kind == "damage" || event.Kind == "overload") {
			t.Fatalf("Kibo dealt damage: %+v", event)
		}
	}
	mantis := combat.KiboTarget(1)
	want := map[string]map[int]float64{
		"导电体":      {0: .14, combat.KiboTarget(0): .14, mantis: .14},
		"快速充电":     {mantis: .072},
		"雷暴旋风":     {mantis: .06},
		"雷超限":      {mantis: .003},
		"受到伤害提高·大": {combat.Enemy: .08},
	}
	for _, buff := range result.Buffs {
		targets, check := want[buff.ID]
		if !check {
			continue
		}
		amount, found := targets[buff.Target]
		if !found || math.Abs(buff.Amount-amount) > 1e-9 {
			t.Fatalf("unexpected buff: %+v", buff)
		}
		delete(targets, buff.Target)
	}
	for name, targets := range want {
		if len(targets) != 0 {
			t.Errorf("missing %s for %v", name, targets)
		}
	}
}
