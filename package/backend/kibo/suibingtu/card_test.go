package suibingtu_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestIceAlliesAndEntryTraitFollowPartySwitch(t *testing.T) {
	first, second := 0, 1
	req := combat.Request{
		Team: []combat.Build{
			{ID: "ruby", Kibo: &combat.Attachment{ID: "suibingtu"}},
			{ID: "maple", Kibo: &combat.Attachment{ID: "liyahu"}},
		},
		Actions: []combat.Input{
			{Action: combat.Switch, Slot: &second}, {Action: combat.Light},
			{Action: combat.Switch, Slot: &first}, {Action: combat.Kibo},
		},
	}
	result, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marks["ice"] != 1 {
		t.Fatalf("ice marks = %v", result.Marks)
	}
	recipients := map[int]bool{}
	entryCount := 0
	for _, e := range result.Events {
		if e.Kind != "buff" {
			continue
		}
		if e.Name == "架势破坏效率提高·大" && e.Stat == "breakEfficiency" && e.Value == .35 {
			recipients[*e.Target] = true
		}
		if e.Name == "机灵可爱" {
			entryCount++
			if e.TimeMS != 500 || *e.Target != combat.KiboTarget(first) || e.DurationMS != 16000 {
				t.Fatalf("unexpected entry proc: %+v", e)
			}
		}
	}
	if len(recipients) != 2 || !recipients[combat.KiboTarget(first)] || !recipients[combat.KiboTarget(second)] || entryCount != 2 {
		t.Fatalf("ice recipients = %v, entry buffs = %d", recipients, entryCount)
	}
}
