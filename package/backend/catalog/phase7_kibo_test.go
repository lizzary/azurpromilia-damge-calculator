package catalog_test

import (
	"math"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestKiboToughnessEffectsOnCharacterHit(t *testing.T) {
	registry := catalog.New()
	for _, tc := range []struct {
		partner, character string
		multiplier         float64
	}{
		{"yanzongbazhu", "lanxiangzi", 1.70},
		{"suibingtu", "lanxiangzi", 1.35}, // 主冰
		{"suibingtu", "luruka", 1.35},     // 副冰
		{"suibingtu", "ruby", 1},
		{"biyulinglong", "lanxiangzi", 1}, // 仅奇波自身
		{"sencailingdie", "lanxiangzi", 1},
	} {
		t.Run(tc.partner+"/"+tc.character, func(t *testing.T) {
			req := combat.Request{
				Team:    []combat.Build{{ID: tc.character}},
				Target:  combat.TargetOptions{Level: 90, ToughnessMode: "finite"},
				Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Light}},
			}
			baseline, err := registry.Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			baseLoss := baseline.Target.MaxToughness - baseline.Target.Toughness
			if baseLoss <= 0 {
				t.Fatalf("unmodified light attack removed %g toughness", baseLoss)
			}
			req.Team[0].Kibo = &combat.Attachment{ID: tc.partner}
			got, err := registry.Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			loss := got.Target.MaxToughness - got.Target.Toughness
			if math.Abs(loss-baseLoss*tc.multiplier) > 1e-6 {
				t.Fatalf("toughness loss %g, want %g × %g", loss, baseLoss, tc.multiplier)
			}
			if tc.partner == "sencailingdie" && !slices.ContainsFunc(got.Buffs, func(b combat.BuffState) bool {
				return b.Target == combat.KiboTarget(0) && b.ID == "机灵可爱" &&
					b.Stat == "breakEfficiency" && b.Amount == .14 && b.EndMS == 16000
			}) {
				t.Fatal("missing butterfly's own entry toughness buff")
			}
		})
	}
}

func TestBrokenTargetKiboTraitsRequireKiboAttack(t *testing.T) {
	registry := catalog.New()
	req := combat.Request{
		Team:    []combat.Build{{ID: "lanxiangzi"}},
		Target:  combat.TargetOptions{ToughnessMode: "broken"},
		Actions: []combat.Input{{Action: combat.Kibo}, {Action: combat.Light}},
	}
	baseline, err := registry.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"liyahu", "sanjiaoxi", "juedouxi"} {
		req.Team[0].Kibo = &combat.Attachment{ID: id}
		got, err := registry.Simulate(req)
		if err != nil {
			t.Fatal(err)
		}
		if got.TotalDamage != baseline.TotalDamage || got.Target.HP != baseline.Target.HP {
			t.Errorf("%s changed character hit vs broken target: %g damage, want %g", id, got.TotalDamage, baseline.TotalDamage)
		}
	}
}

// The test partner keeps the registered Kibo's trait and supplies one attack
// so its damage can be checked independently of the support-only action list.
type strikingKibo struct{ combat.Setup }

func (strikingKibo) Plan(_ combat.Context, a combat.Action, _ int) combat.Move {
	if a != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: "测试打击", Apply: func(c combat.Context) { c.Hit("测试打击", "earth", 1) }}
}

func TestKiboAttackAgainstBrokenTarget(t *testing.T) {
	for _, tc := range []struct {
		id           string
		attack, crit float64
	}{
		{"juedouxi", 115, 1.5},
		{"sanjiaoxi", 115, 1.5},
		{"liyahu", 100, 1.82},
	} {
		t.Run(tc.id, func(t *testing.T) {
			registry := catalog.New()
			pet := registry.Accessories[combat.Kibos][tc.id]
			pet.Definition.Levels = map[int]combat.Stats{1: {Attack: 100, CritRate: 1, CritDamage: 1.5}}
			create := pet.New
			pet.New = func(a combat.Attachment) combat.Card { return strikingKibo{create(a).(combat.Setup)} }
			registry.Accessories[combat.Kibos][tc.id] = pet
			for _, mode := range []string{"finite", "broken"} {
				got, err := registry.Simulate(combat.Request{
					Team:    []combat.Build{{ID: "lily", Kibo: &combat.Attachment{ID: tc.id, Level: 1}}},
					Target:  combat.TargetOptions{Level: 1, ToughnessMode: mode},
					Actions: []combat.Input{{Action: combat.Kibo}},
				})
				if err != nil {
					t.Fatal(err)
				}
				const defenseFactor = 505.0 / (505 + 580)
				want := 100 * 1.5 * defenseFactor
				if mode == "broken" {
					want = tc.attack * tc.crit * defenseFactor * 1.5
				}
				if math.Abs(got.TotalDamage-want) > 1e-8 {
					t.Errorf("%s target: damage %g, want %g", mode, got.TotalDamage, want)
				}
			}
		})
	}
}
