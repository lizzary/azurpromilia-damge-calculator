package liaoyanchilong_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestDragonFlameOnlyChangesKibosOwnSkillBonus(t *testing.T) {
	req := combat.Request{Team: []combat.Build{{ID: "lily", Kibo: &combat.Attachment{ID: "liaoyanchilong"}}}}
	for casts, remaining := range []float64{.54, .36, .18, 0, 0} {
		got, err := catalog.New().Simulate(req)
		if err != nil {
			t.Fatal(err)
		}
		var flame float64
		var critBuffs int
		for _, b := range got.Buffs {
			switch b.ID {
			case "龙炎":
				if b.Target != combat.KiboTarget(0) || b.Stat != "kiboSkillDamage" {
					t.Fatal(b)
				}
				flame = b.Amount
			case "暴击伤害提高·大":
				if (b.Target != 0 && b.Target != combat.KiboTarget(0)) || b.Amount != .16 || b.EndMS != 16000 {
					t.Fatal(b)
				}
				critBuffs++
			}
		}
		if math.Abs(flame-remaining) > 1e-10 || (casts > 0 && critBuffs != 2) || got.TotalDamage != 0 {
			t.Fatalf("casts %d flame %g crit buffs %d damage %g", casts, flame, critBuffs, got.TotalDamage)
		}
		req.Actions = append(req.Actions, combat.Input{Action: combat.Kibo})
	}
}
