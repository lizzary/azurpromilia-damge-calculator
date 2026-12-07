package catalog_test

import (
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase62SpiritCountsOnlyWearerMarkConsumption(t *testing.T) {
	for _, tc := range []struct {
		spirit, kibo, element, buff string
		wantTimes                   []int
	}{
		{"waitfordinner", "luoxingmao", "light", "美味稍等片刻", []int{2000, 3000}},
		{"impatience", "dianjutang", "thunder", "迫不及待", []int{3000}},
		{"chargetime", "senfufu", "wood", "充能时间·重击", []int{2000, 3000}},
	} {
		t.Run(tc.spirit, func(t *testing.T) {
			r := catalog.New()
			build := addSpiritProbe(r, "carrier", "破坏", tc.spirit, spiritProbe{
				combat.Skill: func(c combat.Context) { c.AddMarks(tc.element, 4) },
				combat.Heavy: func(c combat.Context) { c.ConsumeMarks(tc.element, 1) },
			})
			build.Kibo = &combat.Attachment{ID: tc.kibo}
			events := spiritEvents(t, r, []combat.Build{build}, spiritActionList(combat.Skill, combat.Kibo, combat.Heavy, combat.Heavy))
			assertSpiritBuffTimes(t, events, tc.buff, tc.wantTimes...)
		})
	}
}

func TestPhase62SpiritDistinguishesPartnerHealingAndReceivedShields(t *testing.T) {
	for _, tc := range []struct{ spirit, kibo string }{
		{"secretwatch", "jingjingying"}, {"dulutraining", "mokongqiu"}, {"climbingcub", "jingjingying"},
	} {
		t.Run(tc.spirit, func(t *testing.T) {
			r := catalog.New()
			build := addSpiritProbe(r, "carrier", "赋予", tc.spirit, spiritProbe{
				combat.Ultimate: func(combat.Context) {}, combat.Light: func(combat.Context) {},
			})
			ch := r.Characters[build.ID]
			ch.Definition.Parameters = map[string]float64{"ultimateEnergy": 100}
			r.Characters[build.ID] = ch
			k := r.Accessories[combat.Kibos][tc.kibo]
			k.Definition.Levels = map[int]combat.Stats{1: {HP: 1000, Attack: 100}}
			r.Accessories[combat.Kibos][tc.kibo] = k
			build.Kibo = &combat.Attachment{ID: tc.kibo}
			got, err := r.Simulate(combat.Request{
				Team:    []combat.Build{build},
				Actions: spiritActionList(combat.Ultimate, combat.Kibo, combat.Light),
			})
			if err != nil {
				t.Fatal(err)
			}
			switch tc.spirit {
			case "secretwatch":
				assertSpiritBuffTimes(t, got.Events, "暗中观察")
			case "dulutraining":
				if got.Members[0].Energy != 0 {
					t.Fatalf("Kibo healing restored %v energy to its partner", got.Members[0].Energy)
				}
			case "climbingcub":
				assertSpiritBuffTimes(t, got.Events, "攀高的幼崽", 1000)
			}
		})
	}
}
