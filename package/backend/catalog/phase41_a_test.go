package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

// Independent pencil-and-paper estimates for a level 90 training target, level 1
// skills and attachments. Each expected subtotal precedes the simulation.
func TestPhase41PeipeiLanxiangziRubyDamage(t *testing.T) {
	const (
		a = combat.Light
		h = combat.Heavy
		e = combat.Skill
		q = combat.Ultimate
		k = combat.Kibo
	)
	// 950 defense and level 90 yield 1/(2 − penetration). Each enhanced heavy
	// adds its 8% penetration only after landing. Q gives the second earth mark.
	peipeiUnit := (651. + 53) * 1.16 * (1 + 170./4000) * 1.025
	peipeiTotal := peipeiUnit * ((3.60+13.25+.25+1.35*1.20+1)/2 +
		(2*1.20+1)/1.92 + (.55+1.35*1.20+1)/1.84)

	// E summons, the fourth light upgrades, Q upgrades to form III. The coffin
	// hits at 4 and 7 s. One ice mark gives 0.3% penetration after the E hit.
	lanUnit := (730. + 57) * (1 + 245./4000) * 1.025
	lanTotal := lanUnit * (1.16*1.35/2 + 1.214/1.997*(2.09*1.06+
		(.36+.60+1.64)*1.12+(.60+.60+.81+.20)*(1+.18+.008)*1.15))

	// The first shot spends the one round from heavy. The next returns to
	// normal stage one. Q consumes the fire mark; burning begins beyond this axis.
	rubyUnit := (730. + 53) * (1 + 377./4000) / 2
	rubyTotal := rubyUnit * (1.165*(.60*1.04*(1+.09*.5)+.16*1.08*(1+.13*.5)+12.12*(1+.13*.5)) +
		1.16*.4*(1+377./100))

	for _, tc := range []struct {
		id, spirit string
		moves      []combat.Action
		ms         int
		want       float64
	}{
		{"peipei", "farmingtime", []combat.Action{k, e, q, a, h, h, a, h}, 6000, peipeiTotal},
		{"lanxiangzi", "futurestar", []combat.Action{k, e, a, a, a, a, h, q, h, h}, 7000, lanTotal},
		{"ruby", "farmingtime", []combat.Action{k, h, a, a, q}, 3000, rubyTotal},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := combat.Request{Team: []combat.Build{{ID: tc.id, Level: 90,
				Kibo: &combat.Attachment{ID: "yinbawa", Level: 1}, Spirit: &combat.Attachment{ID: tc.spirit, Level: 1}}}}
			for _, action := range tc.moves {
				req.Actions = append(req.Actions, combat.Input{Action: action})
			}
			result, err := registryWithTargetDefense(950).Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("手算 %.2f，模拟 %.2f，时长 %d ms", tc.want, result.TotalDamage, result.DurationMS)
			if result.DurationMS != tc.ms || math.Abs(result.TotalDamage-tc.want) > .02 {
				t.Fatalf("手算与模拟不符，预期 %d ms、%.2f 伤害", tc.ms, tc.want)
			}
		})
	}
}

func TestLanxiangziCoffinFromBench(t *testing.T) {
	// At t=1 E summons form I. Exit upgrades to form II. The last of six
	// three-second ticks occurs at t=19 and is credited to the off-field owner.
	slot := 1
	req := combat.Request{Team: []combat.Build{{ID: "lanxiangzi"}, {ID: "maple"}},
		Actions: []combat.Input{{Action: combat.Skill}, {Action: combat.Switch, Slot: &slot}}}
	for range 22 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Heavy})
	}
	res, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	ticks := 0
	for _, ev := range res.Events {
		if ev.Kind == "damage" && ev.Name == "幽寒柩·第二型" {
			ticks++
			if ev.Slot != 0 || ev.TimeMS != 1000+ticks*3000 {
				t.Fatal(ev)
			}
		}
	}
	if ticks != 6 {
		t.Fatalf("后台木棺触发 %d 次，预期 6 次", ticks)
	}
}

func TestRubyTwelveShotsAndInfiniteAmmoExpiry(t *testing.T) {
	req := combat.Request{
		Team:    []combat.Build{{ID: "ruby", Spirit: &combat.Attachment{ID: "farmingtime"}, Kibo: &combat.Attachment{ID: "yinbawa"}}},
		Actions: []combat.Input{{Action: combat.Heavy}, {Action: combat.Ultimate}},
	}
	for range 13 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	res, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var shots []combat.Event
	var ammo []combat.Event
	for _, ev := range res.Events {
		if ev.Action == combat.Light && ev.Kind == "damage" {
			shots = append(shots, ev)
		}
		if ev.Action == combat.Light && ev.Kind == "resource" && ev.Name == "弹药" {
			ammo = append(ammo, ev)
		}
	}
	// The tenth shot starts before t=7. The next two spend rounds. Stage 12
	// deals double the four regular hits at stage 11, then the chain restarts.
	if len(ammo) != 2 || ammo[0].TimeMS != 7500 || ammo[1].Value != 10 {
		t.Fatalf("弹药扣除事件 %v", ammo)
	}
	if len(shots) != 13 || math.Abs(shots[11].Value-2*shots[10].Value) > 1e-6 || shots[12].Name != "灵感的火花·第1段" {
		t.Fatalf("十二连终结段错误 %v", shots)
	}
}
