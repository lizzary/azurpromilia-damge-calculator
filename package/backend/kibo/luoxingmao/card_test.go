package luoxingmao_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
	"azurpromilia/kibo/luoxingmao"
)

func TestStarVolleyConsumesOneLightMarkWithoutAttacking(t *testing.T) {
	next := 1
	r := catalog.New()
	cat := luoxingmao.Kibo
	cat.Definition.Levels = map[int]combat.Stats{1: {Attack: 100}}
	r.Accessories[combat.Kibos][cat.Definition.ID] = cat
	got, err := r.Simulate(combat.Request{
		Team:    []combat.Build{{ID: "xiaoyu", Kibo: &combat.Attachment{ID: "rongxinbulini"}}, {ID: "maple", Kibo: &combat.Attachment{ID: cat.Definition.ID}}},
		Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Switch, Slot: &next}, {Action: combat.Kibo}},
	})
	if err != nil {
		t.Fatal(err)
	}
	consumed := 0
	for _, e := range got.Events {
		if e.Action == combat.Kibo && e.Kind == "markConsumed" && e.Element == "light" {
			consumed += int(e.Value)
		}
		if e.Action == combat.Kibo && (e.Kind == "damage" || e.Kind == "overload") {
			t.Fatalf("unexpected Kibo damage: %+v", e)
		}
	}
	if consumed != 1 || got.Marks["light"] != 1 {
		t.Fatalf("consumed %d light marks; remaining %v", consumed, got.Marks)
	}
}
