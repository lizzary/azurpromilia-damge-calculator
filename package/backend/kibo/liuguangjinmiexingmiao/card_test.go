package liuguangjinmiexingmiao_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestStarlightChargesAndDebuff(t *testing.T) {
	req := combat.Request{Team: []combat.Build{{ID: "xiaoyu", Kibo: &combat.Attachment{ID: "liuguangjinmiexingmiao"}}}}
	lights := func(count int) {
		for i := 0; i < count; i++ {
			req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
		}
	}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo})
	lights(80) // The first debuff expires, then two independent 20 s charges fill.
	req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo}, combat.Input{Action: combat.Kibo})
	r, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var volleys []int
	var hits, charges int
	for _, e := range r.Events {
		switch {
		case e.Kind == "buff" && e.Name == "星光":
			charges++
			if e.TimeMS != charges*20000 || e.Value != float64(charges) || e.Target == nil || *e.Target != combat.KiboTarget(0) {
				t.Fatalf("charge %d = %+v", charges, e)
			}
		case e.Kind == "buff" && e.Name == "烬灭":
			hits++
			wantStacks := min(hits, 10)
			if len(volleys) == 2 {
				wantStacks = 10
			}
			if e.Target == nil || *e.Target != combat.Enemy || e.DurationMS != 16000 || math.Abs(e.Value+.016*float64(wantStacks)) > 1e-9 {
				t.Fatalf("volley %d, hit %d = %+v", len(volleys), hits, e)
			}
		case e.Kind == "action" && e.Action == combat.Kibo:
			volleys = append(volleys, hits)
			hits = 0
		}
	}
	if charges != 2 || len(volleys) != 3 || volleys[0] != 6 || volleys[1] != 18 || volleys[2] != 6 {
		t.Fatalf("charges %d, volley sizes %v", charges, volleys)
	}
}
