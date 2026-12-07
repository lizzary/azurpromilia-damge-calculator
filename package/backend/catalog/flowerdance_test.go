package catalog_test

import (
	"math"
	"reflect"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestFlowerDanceStacksFollowExecutedMove(t *testing.T) {
	// 3.5 秒时重击消耗五段轻击所给的风印。其后 Q 和 E 各把轻击派生为重击。
	req := combat.Request{Team: []combat.Build{{ID: "xiaoyu", Spirit: &combat.Attachment{ID: "flowerdance", Level: 90}}}}
	for _, a := range []combat.Action{
		combat.Light, combat.Kibo, combat.Light, combat.Light, combat.Light, combat.Light,
		combat.Heavy, combat.Ultimate, combat.Light, combat.Skill, combat.Light,
		combat.Heavy, combat.Heavy, combat.Heavy, combat.Light,
	} {
		req.Actions = append(req.Actions, combat.Input{Action: a})
	}
	result, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	type change struct {
		at     int
		stacks int
	}
	var got []change
	var windHit float64
	for _, e := range result.Events {
		if e.Name == "花舞" && e.Kind == "buff" {
			stacks := int(math.Round(e.Value / .065))
			if math.Abs(e.Value-float64(stacks)*.065) > 1e-9 || e.DurationMS != 4000 {
				t.Fatal(e)
			}
			got = append(got, change{e.TimeMS, stacks})
		}
		if e.Name == "花舞" && e.Kind == "buffExpired" {
			got = append(got, change{e.TimeMS, 0})
		}
		if e.Kind == "overload" && e.Element == "wind" && e.TimeMS == 3500 {
			windHit = e.Value
		}
	}
	want := []change{{500, 1}, {1000, 2}, {1500, 3}, {2000, 3}, {2500, 3}, {4500, 3}, {6500, 3}, {10500, 0}, {11000, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("flower dance changes = %v, want %v", got, want)
	}
	// 90 级小玉 + 灵子：1299 攻、643 强度。触发超限的第一击只吃此前的三层花舞。
	wantDamage := 1299 * .4 * (950.0 / (950 + 1092)) * (1 + 643.0/4000) * (1 + 643.0/100) * (1 + 3*.065)
	if math.Abs(windHit-wantDamage) > 1e-8 {
		t.Fatalf("first wind overload = %f, want %f", windHit, wantDamage)
	}
}

func TestFlowerDanceWindAndLightOverloadRefreshStrength(t *testing.T) {
	xiaoyuSlot := 1
	req := combat.Request{
		Team: []combat.Build{{ID: "maple"}, {ID: "xiaoyu", Spirit: &combat.Attachment{ID: "flowerdance", Level: 90}}},
		Actions: []combat.Input{
			{Action: combat.Skill}, {Action: combat.Switch, Slot: &xiaoyuSlot},
			{Action: combat.Heavy}, {Action: combat.Heavy}, {Action: combat.Heavy}, {Action: combat.Ultimate},
		},
	}
	for range 8 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Heavy})
	}
	result, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	var hits []float64
	var elements []string
	var refreshes, expiredAt int
	for _, e := range result.Events {
		switch {
		case e.Kind == "overload" && e.Slot == xiaoyuSlot:
			elements = append(elements, e.Element)
			hits = append(hits, e.Value)
		case e.Name == "花之舞" && e.Kind == "buff":
			if e.Value != .20 || e.DurationMS != 8000 || e.Target == nil || *e.Target != xiaoyuSlot ||
				e.TimeMS != 6000 || len(hits) != refreshes+1 {
				t.Fatalf("unexpected strength buff after %d hits: %+v", len(hits), e)
			}
			refreshes++
		case e.Name == "花之舞" && e.Kind == "buffExpired":
			expiredAt = e.TimeMS
		}
	}
	if !reflect.DeepEqual(elements, []string{"wind", "wind", "light", "light"}) || refreshes != 4 || expiredAt != 14000 {
		t.Fatalf("overloads %v, strength refreshes %d, expired at %d ms", elements, refreshes, expiredAt)
	}
	// 第二枚风印起吃到 20% 超限强度；同毫秒后续光印只刷新持续时间。
	strengthFactor := func(bonus float64) float64 {
		s := 643 * (1 + .25 + bonus) // 与君结缘 25%
		return (1 + s/4000) * (1 + s/100)
	}
	want := hits[0] * strengthFactor(.20) / strengthFactor(0)
	for _, hit := range hits[1:] {
		if math.Abs(hit-want) > 1e-8 {
			t.Fatalf("boosted overloads %v, want %f", hits, want)
		}
	}
}
