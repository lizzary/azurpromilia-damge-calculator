package catalog_test

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// The same inputs and Kibo in every round isolate the nine sampled spirits.
func phase51Rotation() combat.Request {
	req := combat.Request{Team: []combat.Build{
		{ID: "ruby", Level: 90, Kibo: &combat.Attachment{ID: "sencailingdie", Level: 1}},
		{ID: "anais", Level: 90, Kibo: &combat.Attachment{ID: "yinbawa", Level: 1}},
		{ID: "shalle", Level: 90, Kibo: &combat.Attachment{ID: "tuotuolong", Level: 1}},
	}}
	for slot, actions := range [][]combat.Action{
		{combat.Kibo, combat.Skill, combat.Ultimate, combat.Light, combat.Light, combat.Heavy},
		{combat.Kibo, combat.Skill, combat.Ultimate, combat.Light, combat.Light, combat.Heavy, combat.Light},
		{combat.Kibo, combat.Skill, combat.Ultimate, combat.Heavy, combat.Light, combat.Light},
	} {
		for _, action := range actions {
			req.Actions = append(req.Actions, combat.Input{Action: action})
		}
		next := (slot + 1) % len(req.Team)
		req.Actions = append(req.Actions, combat.Input{Action: combat.Switch, Slot: &next})
	}
	return req
}

func TestPhase51GoldSpiritRotations(t *testing.T) {
	registry := catalog.New()
	draw := rand.New(rand.NewSource(510))
	used := make(map[string]bool)
	// Independent, rounded estimates from docs/阶段5.1轮换.md, computed before simulation.
	for round, tc := range []struct {
		spirits [3]string
		damage  [3]float64
		total   float64
	}{
		{[3]string{"accumulation", "rebirth", "training"}, [3]float64{9061.57, 2998.05, 32783.53}, 44843.15},
		{[3]string{"fullswing", "forestball", "nightlonging"}, [3]float64{8566.25, 3200.46, 35249.65}, 47016.36},
		{[3]string{"kitchensecret", "arrowedge", "surgingwaves"}, [3]float64{8284.37, 2967.92, 27238.70}, 38490.99},
	} {
		req := phase51Rotation()
		var picks [3]string
		for slot, member := range req.Team {
			role := registry.Characters[member.ID].Definition.Role
			var candidates []string
			for id, spirit := range registry.Accessories[combat.Spirits] {
				if spirit.Rarity == "金色" && !used[id] && (spirit.Definition.Role == "" || spirit.Definition.Role == role) {
					candidates = append(candidates, id)
				}
			}
			if len(candidates) == 0 {
				t.Fatalf("第 %d 轮：%s 没有可抽取的金色灵子", round+1, member.ID)
			}
			slices.Sort(candidates)
			id := candidates[draw.Intn(len(candidates))]
			used[id] = true
			picks[slot] = id
			req.Team[slot].Spirit = &combat.Attachment{ID: id, Level: 1}
		}
		t.Run(fmt.Sprintf("round_%d", round+1), func(t *testing.T) {
			if picks != tc.spirits {
				t.Fatalf("抽样 %v 与手算装配 %v 不符", picks, tc.spirits)
			}
			got, err := registry.Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if got.DurationMS != 14500 || got.Active != 0 {
				t.Fatalf("时长 %d ms，结束槽位 %d", got.DurationMS, got.Active)
			}
			for slot, member := range got.Members {
				if math.Abs(member.Damage-tc.damage[slot]) > .02 {
					t.Errorf("%s + %s：手算 %.2f，模拟 %.2f", member.ID, picks[slot], tc.damage[slot], member.Damage)
				}
			}
			t.Logf("%v：手算 %.2f，模拟 %.2f，偏差 %+.5f%%", picks, tc.total, got.TotalDamage, 100*(got.TotalDamage/tc.total-1))
			if math.Abs(got.TotalDamage-tc.total) > .02 {
				t.Errorf("总伤害与手算差值 %.4f", got.TotalDamage-tc.total)
			}
		})
	}
}
