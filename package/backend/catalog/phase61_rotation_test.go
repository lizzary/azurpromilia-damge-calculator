package catalog_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"azurpromilia/combat"
)

func TestPhase61KiboRotations(t *testing.T) {
	// Use the requirements document's order so later catalog additions cannot change the draw.
	pool := []string{
		"tiezongbazhu", "yanzongbazhu", "juedouxi", "leiguanmao", "sencailingdie",
		"qieyingzhiyi", "keruixia", "amaerdiya", "menghuajiuwei", "fengyishijiu",
		"kukuerke", "biyulinglong", "liaoyanchilong", "xingyunyiou", "rongxinbulini",
	}
	draw := rand.New(rand.NewSource(610)).Perm(len(pool))
	registry := registryWithTargetDefense(950)
	for round, tc := range []struct {
		kibos  [3]string
		damage [3]float64
		total  float64
	}{
		{[3]string{"kukuerke", "xingyunyiou", "tiezongbazhu"}, [3]float64{7603.65, 9247.77, 14547.14}, 31398.55},
		{[3]string{"yanzongbazhu", "biyulinglong", "amaerdiya"}, [3]float64{7603.65, 7296.35, 17616.92}, 32516.92},
	} {
		t.Run(fmt.Sprintf("round_%d", round+1), func(t *testing.T) {
			// This hand calculation assumes a target that keeps its stance.
			req := combat.Request{Target: combat.TargetOptions{ToughnessMode: "infinite"}, Team: []combat.Build{
				{ID: "ruby", Level: 90, Spirit: &combat.Attachment{ID: "sleepbaby"}},
				{ID: "cathbelle", Level: 90, Spirit: &combat.Attachment{ID: "juicestone"}},
				{ID: "shalle", Level: 90, Spirit: &combat.Attachment{ID: "farmingtime"}},
			}}
			for slot := range req.Team {
				id := pool[draw[round*3+slot]]
				if id != tc.kibos[slot] {
					t.Fatalf("slot %d drew %s, hand estimate uses %s", slot, id, tc.kibos[slot])
				}
				req.Team[slot].Kibo = &combat.Attachment{ID: id, Level: 90}
				actions := []combat.Action{combat.Kibo, combat.Skill, combat.Ultimate, combat.Light, combat.Light, combat.Heavy}
				if slot == 2 {
					// 夏儿先投枪，随后两次轻击派生至第五、六段。
					actions = []combat.Action{combat.Kibo, combat.Skill, combat.Ultimate, combat.Heavy, combat.Light, combat.Light}
				}
				for _, action := range actions {
					req.Actions = append(req.Actions, combat.Input{Action: action})
				}
				next := (slot + 1) % len(req.Team)
				req.Actions = append(req.Actions, combat.Input{Action: combat.Switch, Slot: &next})
			}

			got, err := registry.Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if got.DurationMS != 15000 || got.Active != 0 {
				t.Errorf("duration %d ms, final slot %d", got.DurationMS, got.Active)
			}
			for slot, want := range tc.damage {
				if diff := math.Abs(got.Members[slot].Damage - want); !(diff <= .02) {
					t.Errorf("%s + %s: hand %.2f, simulated %.2f", req.Team[slot].ID, tc.kibos[slot], want, got.Members[slot].Damage)
				}
			}
			t.Logf("%v：手算 %.2f，模拟 %.2f", tc.kibos, tc.total, got.TotalDamage)
			if diff := math.Abs(got.TotalDamage - tc.total); !(diff <= .02) {
				t.Errorf("total differs from hand estimate by %.4f", diff)
			}
		})
	}
}
