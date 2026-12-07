package catalog_test

import (
	"math"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase62ActiveEffects(t *testing.T) {
	type buff struct {
		stat          string
		target, endMS int
		amounts       []float64 // one shared value or a value for each active skill level
	}
	self := combat.KiboTarget(0)
	registry := catalog.New()
	for _, tc := range []struct {
		id, skill, mark string
		buffs           []buff
	}{
		{"sirong", "绒心光线", "", nil},
		{"sanjiaoxi", "砸地锤击", "", []buff{{"brokenAttackPct", self, combat.Permanent, []float64{.15}}}},
		{"luoyilai", "光耀连袭", "", []buff{{"lightVulnerability", combat.Enemy, 5000, []float64{.43}}}},
		{"tingyushou", "雷霆闪击", "thunder", []buff{{"vulnerability", combat.Enemy, 16000, []float64{.08}}}},
		{"liyahu", "冰牙横扫", "", []buff{
			{"brokenCritDamage", self, combat.Permanent, []float64{.32}},
			{"critRate", self, 16000, []float64{.04}},
		}},
		{"heibaiwuan", "摄灵领域", "dark", []buff{
			{"critRate", combat.Team, combat.Permanent, []float64{.095}},
			{"critDamage", combat.Team, 16000, []float64{.368, .432, .528, .624, .688}},
		}},
		{"zuanshanxi", "钻山猛击", "", []buff{
			{"damageReduction", self, combat.Permanent, []float64{.60}},
			{"taunt", combat.Enemy, 8000, []float64{1}},
			{"defensePct", combat.Team, 16000, []float64{.276, .324, .396, .468, .516}},
		}},
		{"mokongqiu", "摩空速运", "", []buff{
			{"strengthPct", combat.Team, 16000, []float64{.345, .405, .495, .585, .645}},
			{"windDamage", self, 8000, []float64{.43}},
			{"windDamage", 0, 8000, []float64{.43}},
		}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			for level := 1; level <= 5; level++ {
				pet := &combat.Attachment{ID: tc.id, Skills: map[string]int{"active": level}}
				got, err := registry.Simulate(combat.Request{
					Team:    []combat.Build{{ID: "maple", Kibo: pet}},
					Actions: []combat.Input{{Action: combat.Kibo}},
				})
				if err != nil {
					t.Fatal(err)
				}
				released := slices.ContainsFunc(got.Events, func(e combat.Event) bool {
					return e.Kind == "action" && e.Action == combat.Kibo && e.Name == tc.skill
				})
				if !released || got.TotalDamage != 0 || got.DurationMS != 0 {
					t.Fatalf("Lv.%d: released=%v, damage=%v, duration=%d", level, released, got.TotalDamage, got.DurationMS)
				}
				if tc.mark != "" && got.Marks[tc.mark] != 1 || tc.mark == "" && len(got.Marks) > 0 {
					t.Fatalf("Lv.%d: unexpected marks %v", level, got.Marks)
				}
				if len(got.Buffs) != len(tc.buffs) {
					t.Fatalf("Lv.%d: unexpected buffs %+v", level, got.Buffs)
				}
				for _, want := range tc.buffs {
					amount := want.amounts[min(level, len(want.amounts))-1]
					if !slices.ContainsFunc(got.Buffs, func(b combat.BuffState) bool {
						return b.Stat == want.stat && b.Target == want.target && b.EndMS == want.endMS && math.Abs(b.Amount-amount) < 1e-9
					}) {
						t.Fatalf("Lv.%d: missing %s %v for target %d until %d, got %+v", level, want.stat, amount, want.target, want.endMS, got.Buffs)
					}
				}
			}
		})
	}
}
