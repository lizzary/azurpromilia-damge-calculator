package catalog_test

import (
	"math"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase61BeastActiveEffects(t *testing.T) {
	r := catalog.New()
	for _, tc := range []struct {
		id, move, stat string
		target         int
		amounts        []float64
	}{
		{"tiezongbazhu", "霸主奔袭", "thunderDamage", combat.Team, []float64{.23, .27, .33, .39, .43}},
		{"yanzongbazhu", "烈焰滚滚", "breakVulnerability", combat.Enemy, []float64{.70, .70, .70, .70, .70}},
		{"juedouxi", "角斗重锤", "brokenAttackPct", combat.KiboTarget(0), []float64{.15, .15, .15, .15, .15}},
		{"leiguanmao", "雷冠之力", "", 0, nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			for level := 1; level <= 5; level++ {
				pet := &combat.Attachment{ID: tc.id, Skills: map[string]int{"active": level}}
				got, err := r.Simulate(combat.Request{
					Team:    []combat.Build{{ID: "xiaoyu", Kibo: pet}},
					Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Kibo}},
				})
				if err != nil {
					t.Fatal(err)
				}
				if got.TotalDamage != 0 || got.DurationMS != 0 {
					t.Fatalf("level %d cast dealt %v damage in %d ms", level, got.TotalDamage, got.DurationMS)
				}
				casts := 0
				for _, e := range got.Events {
					if e.Kind == "action" && e.Action == combat.Kibo && e.Name == tc.move {
						casts++
					}
				}
				if casts != 2 {
					t.Fatalf("level %d: expected two %s casts, got %d", level, tc.move, casts)
				}
				if tc.stat == "" {
					if len(got.Buffs) != 0 {
						t.Fatalf("level %d attack-only skill granted %+v", level, got.Buffs)
					}
					continue
				}
				if len(got.Buffs) != 1 {
					t.Fatalf("level %d refreshed effects = %+v", level, got.Buffs)
				}
				b := got.Buffs[0]
				wantEnd := 16000
				if tc.id == "juedouxi" {
					wantEnd = combat.Permanent
				}
				if b.Stat != tc.stat || b.Target != tc.target || b.EndMS != wantEnd || math.Abs(b.Amount-tc.amounts[level-1]) > 1e-8 {
					t.Fatalf("level %d effect = %+v", level, b)
				}
			}
		})
	}
}
