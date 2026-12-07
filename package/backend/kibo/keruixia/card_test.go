package keruixia_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
	"azurpromilia/kibo/keruixia"
)

func TestHarvestFieldRefreshesHealingSchedule(t *testing.T) {
	req := combat.Request{
		Team:    []combat.Build{{ID: "xiaoyu", Kibo: &combat.Attachment{ID: "keruixia", SourceStage: 5}}},
		Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Light}, {Action: combat.Kibo}},
	}
	for i := 0; i < 16; i++ {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	r := catalog.New()
	// Supply an independent Kibo HP panel to exercise the healing multiplier.
	field := keruixia.Kibo
	field.Definition.Levels = map[int]combat.Stats{1: {HP: 1000}}
	r.Accessories[combat.Kibos]["keruixia"] = field
	result, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	ticks := 0
	for _, e := range result.Events {
		if e.Kind == "heal" && e.Name == "丰收领域" {
			ticks++
			if e.TimeMS != ticks*500 || e.Target == nil || *e.Target != combat.Team || e.Value != 77 {
				t.Fatalf("heal %d = %+v", ticks, e)
			}
		}
	}
	if ticks != 16 {
		t.Fatalf("got %d heals, want one from the original field and fifteen from the new one", ticks)
	}
}
