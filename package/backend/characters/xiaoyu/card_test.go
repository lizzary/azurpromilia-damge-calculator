package xiaoyu

import (
	"math"
	"slices"
	"testing"

	"azurpromilia/combat"
)

func simulate(t *testing.T, skills map[string]int, actions ...combat.Action) combat.Result {
	t.Helper()
	r := combat.Registry{Characters: map[string]combat.Character{"xiaoyu": Character}, Dummy: combat.Target{Level: 90}}
	req := combat.Request{Team: []combat.Build{{ID: "xiaoyu", Level: 90, Skills: skills}}}
	for _, a := range actions {
		req.Actions = append(req.Actions, combat.Input{Action: a})
	}
	got, err := r.Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestFullHeavyComboEntersBondOnThirdImpact(t *testing.T) {
	got := simulate(t, nil, combat.Heavy, combat.Heavy, combat.Heavy, combat.Kibo, combat.Light)
	if got.DurationMS != 3500 || got.Marks["wind"] != 2 {
		t.Fatalf("duration %d ms, marks %v", got.DurationMS, got.Marks)
	}
	var bondStart int
	var damage []string
	for _, e := range got.Events {
		if e.Kind == "buff" && e.Name == bond {
			bondStart = e.TimeMS
		}
		if e.Kind == "damage" {
			damage = append(damage, e.Name)
		}
	}
	if bondStart != 3000 || !slices.Equal(damage, []string{"重击", "重击", "重击", "结缘普攻·1"}) {
		t.Fatalf("bond began at %d ms, hits %v", bondStart, damage)
	}
}

func TestBondedSkillBranchAndIndependentKibo(t *testing.T) {
	// 此处大招直接入结缘，零印记也可正常接完派生。
	got := simulate(t, nil, combat.Ultimate, combat.Skill, combat.Kibo, combat.Light, combat.Light, combat.Light)
	var names []string
	var hitTimes []int
	for _, e := range got.Events {
		if e.Kind == "damage" {
			names = append(names, e.Name)
			hitTimes = append(hitTimes, e.TimeMS)
		}
		if e.Name == "强化特殊重击" && e.Kind == "damage" && e.Action != combat.Heavy {
			t.Fatalf("derived action type %q", e.Action)
		}
	}
	want := []string{"世间缘", "落花影", "强化特殊重击", "结缘普攻·3", "强化特殊重击"}
	if !slices.Equal(hitTimes, []int{1000, 2000, 3000, 3500, 4500}) {
		t.Fatalf("unexpected hit times: %v", hitTimes)
	}
	if !slices.Equal(names, want) || got.Marks["wind"] != 0 {
		t.Fatalf("got %v, marks %v", names, got.Marks)
	}
}

func TestOrdinarySpecialConsumesAndResumesAtThirdLight(t *testing.T) {
	got := simulate(t, nil, combat.Light, combat.Light, combat.Light, combat.Light, combat.Light, combat.Kibo, combat.Heavy, combat.Light)
	var consumed, overload int
	lastHit := ""
	for _, e := range got.Events {
		if e.Kind == "overload" && e.Element == "wind" {
			overload++
		}
		if e.Kind == "markConsumed" && e.Element == "wind" {
			consumed += int(e.Value)
		}
		if e.Kind == "damage" {
			lastHit = e.Name
		}
	}
	if consumed != 1 || overload != 1 || lastHit != "画扇春·3" {
		t.Fatalf("consumed %d, overload %d, last hit %q", consumed, overload, lastHit)
	}
}

func TestBondExpiresAtBoundary(t *testing.T) {
	actions := []combat.Action{combat.Ultimate}
	for range 16 {
		actions = append(actions, combat.Light)
	}
	got := simulate(t, nil, actions...)
	var expiredAt int
	lastHit := ""
	for _, e := range got.Events {
		if e.Kind == "buffExpired" && e.Name == bond {
			expiredAt = e.TimeMS
		}
		if e.Kind == "damage" {
			lastHit = e.Name
		}
	}
	if expiredAt != 11000 || lastHit != "画扇春·1" {
		t.Fatalf("expiry %d ms, last hit %q", expiredAt, lastHit)
	}
}

func TestBondedLightSharesAndSkillEnergy(t *testing.T) {
	// 以三次普通重击触发结缘，接下来的 A1–A3 共用一套面板。
	got := simulate(t, nil, combat.Heavy, combat.Heavy, combat.Heavy, combat.Light, combat.Light, combat.Light)
	var hits []float64
	for _, e := range got.Events {
		if e.Kind == "damage" && e.Action == combat.Light {
			hits = append(hits, e.Value)
		}
	}
	if len(hits) != 3 || math.Abs(hits[0]/hits[2]-1.2) > 1e-9 || math.Abs(hits[1]/hits[2]-1.6) > 1e-9 {
		t.Fatalf("bonded light damage %v", hits)
	}
	got = simulate(t, nil, combat.Ultimate, combat.Skill)
	if math.Abs(got.Members[0].Energy-(2.88+.417)) > 1e-9 {
		t.Fatalf("energy %v", got.Members[0].Energy)
	}
}
