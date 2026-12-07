package catalog_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase62KiboRotations(t *testing.T) {
	// Pool order is the phase 6.2 requirements list. Draw once across both rounds.
	pool := []string{
		"sirong", "sanjiaoxi", "luoyilai", "tingyushou", "dianjutang", "suibingtu",
		"liyahu", "senfufu", "lierankuangsha", "heibaiwuan", "luoxingmao",
		"liuguangjinmiexingmiao", "zuanshanxi", "mokongqiu", "yinbawa", "jingjingying", "tuotuolong",
	}
	draw := rand.New(rand.NewSource(620)).Perm(len(pool))
	registry := catalog.New()
	// Rounded, independent estimates from the phase 6.2 calculation in the maintenance guide.
	for round, tc := range []struct {
		kibos  [3]string
		damage [3]float64
		total  float64
	}{
		{[3]string{"tuotuolong", "luoxingmao", "lierankuangsha"}, [3]float64{8451.37, 7084.89, 11529.39}, 27065.64},
		{[3]string{"heibaiwuan", "liuguangjinmiexingmiao", "suibingtu"}, [3]float64{9441.98, 7511.31, 13400.16}, 30353.45},
	} {
		t.Run(fmt.Sprintf("round_%d", round+1), func(t *testing.T) {
			req := combat.Request{Team: []combat.Build{
				{ID: "ruby", Level: 90, Spirit: &combat.Attachment{ID: "sleepbaby"}},
				{ID: "cathbelle", Level: 90, Spirit: &combat.Attachment{ID: "juicestone"}},
				{ID: "shalle", Level: 90, Spirit: &combat.Attachment{ID: "farmingtime"}},
			}}
			for slot := range req.Team {
				id := pool[draw[3*round+slot]]
				if tc.kibos[slot] != id {
					t.Fatalf("slot %d drew %s, expected %s", slot, id, tc.kibos[slot])
				}
				req.Team[slot].Kibo = &combat.Attachment{ID: id, Level: 90}
				for _, action := range []combat.Action{combat.Kibo, combat.Skill, combat.Ultimate, combat.Light, combat.Light} {
					req.Actions = append(req.Actions, combat.Input{Action: action})
				}
				next := (slot + 1) % len(req.Team)
				req.Actions = append(req.Actions, combat.Input{Action: combat.Switch, Slot: &next})
			}
			got, err := registry.Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if got.Active != 0 || got.DurationMS != 12000 {
				t.Fatalf("final slot %d, duration %d ms", got.Active, got.DurationMS)
			}
			for i, want := range tc.damage {
				if diff := math.Abs(got.Members[i].Damage - want); !(diff <= .02) {
					t.Errorf("%s + %s: hand %.2f, simulated %.2f", req.Team[i].ID, tc.kibos[i], want, got.Members[i].Damage)
				}
			}
			t.Logf("%v：手算 %.2f，模拟 %.2f", tc.kibos, tc.total, got.TotalDamage)
			if diff := math.Abs(got.TotalDamage - tc.total); !(diff <= .02) {
				t.Errorf("total differs by %.4f", diff)
			}
		})
	}
}
