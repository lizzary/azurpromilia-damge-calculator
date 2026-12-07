package jingjingying_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
	"azurpromilia/kibo/jingjingying"
)

func TestDanceHealsUseKiboPanelAndFollowTheTeam(t *testing.T) {
	r := catalog.New()
	kibo := jingjingying.Kibo
	kibo.Definition.Levels = map[int]combat.Stats{1: {HP: 1000, Attack: 100}}
	r.Accessories[combat.Kibos][kibo.Definition.ID] = kibo
	next := 1
	req := combat.Request{
		Team:    []combat.Build{{ID: "xiaoyu", Kibo: &combat.Attachment{ID: kibo.Definition.ID, SourceStage: 5}}, {ID: "maple"}},
		Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Light}, {Action: combat.Kibo}, {Action: combat.Switch, Slot: &next}},
	}
	for i := 0; i < 9; i++ {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	got, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var healed, shields int
	wantHeals := []struct {
		time   int
		amount float64
	}{{0, 27}, {500, 27}, {1500, 39}, {2500, 39}, {3500, 39}, {4500, 39}, {4500, 66}}
	for _, e := range got.Events {
		switch {
		case e.Kind == "heal" && (e.Name == "晶萤之舞" || e.Name == "治愈微光"):
			if healed >= len(wantHeals) || e.TimeMS != wantHeals[healed].time || math.Abs(e.Value-wantHeals[healed].amount) > 1e-9 || e.Target == nil || *e.Target != combat.Team {
				t.Fatalf("heal %d = %+v", healed, e)
			}
			healed++
		case e.Kind == "buff" && e.Name == "晶萤之舞":
			if e.Stat != "shield" || e.DurationMS != 10000 || e.Target == nil || *e.Target != combat.Team || e.Value != 50 {
				t.Fatalf("shield = %+v", e)
			}
			shields++
		}
	}
	if healed != len(wantHeals) || shields != 2 || got.Marks["light"] != 2 {
		t.Fatalf("heals %d, shields %d, marks %v", healed, shields, got.Marks)
	}
}
