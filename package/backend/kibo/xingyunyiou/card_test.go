package xingyunyiou_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestNebulaTargetsStacksAndExpiry(t *testing.T) {
	req := combat.Request{
		Team: []combat.Build{
			{ID: "maple", Kibo: &combat.Attachment{ID: "xingyunyiou", SourceStage: 4}},
			{ID: "lanxiangzi", Kibo: &combat.Attachment{ID: "xingyunyiou"}},
			{ID: "lily"},
		},
		Actions: []combat.Input{{Action: combat.Kibo}},
	}
	check := func(stacks int) {
		t.Helper()
		got, err := catalog.New().Simulate(req)
		if err != nil {
			t.Fatal(err)
		}
		var count int
		for _, buff := range got.Buffs {
			var want float64
			switch buff.ID {
			case "星云连射":
				if buff.Target != 1 && buff.Target != combat.KiboTarget(0) && buff.Target != combat.KiboTarget(1) {
					t.Fatalf("attack applied to non-dark target %+v", buff)
				}
				want = .468
			case "幽暗氛围":
				if buff.Target != 0 && buff.Target != combat.KiboTarget(0) {
					t.Fatalf("dark damage applied outside the caster pair %+v", buff)
				}
				want = .34
			case "黑暗星云":
				if buff.Target != combat.Enemy || buff.EndMS != got.DurationMS+12000 {
					t.Fatalf("unexpected vortex target or expiry %+v", buff)
				}
				want = .008 * float64(stacks)
			default:
				continue
			}
			count++
			if math.Abs(buff.Amount-want) > 1e-10 {
				t.Errorf("%+v, want amount %g", buff, want)
			}
		}
		if count != 6 {
			t.Errorf("got %d matching buffs, want 6: %+v", count, got.Buffs)
		}
	}
	check(9)
	req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo})
	check(10)
	// 24 次轻击正好 12 秒，上一组易伤此时已过期。
	for range 24 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo})
	check(9)
}
