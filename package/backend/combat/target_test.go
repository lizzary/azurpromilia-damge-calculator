package combat

import (
	"math"
	"reflect"
	"testing"
)

type targetProbe struct {
	testCard
	react func(Context, Event)
}

func (p targetProbe) OnEvent(c Context, e Event) { p.react(c, e) }

func TestTargetRefillsBeforeFollowupOnSameTick(t *testing.T) {
	r := fixture()
	r.Dummy.Levels = map[int]TargetPanel{90: {HP: 100, Toughness: 20}}
	a := r.Characters["a"]
	a.Definition.Levels[90] = Stats{Attack: 100, BreakPower: 100}
	a.Definition.BreakRatios = map[string]float64{"opening": .25, "followup": .05}
	a.New = func(Build) Card {
		return targetProbe{
			testCard: func(Context, Action, int) Move {
				return Move{Apply: func(c Context) {
					c.Buff(Enemy, "pursuit", "brokenNormalVulnerability", .4, UntilStanceRestored)
					c.Hit("opening", "earth", 2)
				}}
			},
			react: func(c Context, e Event) {
				if e.Kind == "damage" && e.Name == "opening" {
					if c.Stat(Enemy, "hp") != 100 || c.Stat(Enemy, "toughness") != 20 || c.HasBuff(Enemy, "pursuit") {
						t.Fatal("hit listener observed a partially refilled target")
					}
					c.Buff(Enemy, "pursuit", "brokenNormalVulnerability", .1, UntilStanceRestored)
					c.Hit("followup", "earth", .1)
				}
			},
		}
	}
	r.Characters["a"] = a
	got := run(t, r, []Build{{ID: "a"}}, inputs(Light))
	if got.TotalDamage != 210 || got.Target.HP != 90 || got.Target.Toughness != 15 || got.Target.Broken {
		t.Fatal(got)
	}
	var kinds []string
	for _, ev := range got.Events {
		switch ev.Kind {
		case "damage", "stanceBroken", "defeated":
			kinds = append(kinds, ev.Kind)
		}
		if ev.Kind == "damage" && ev.Name == "opening" && (ev.HPLoss != 100 || ev.ToughnessLoss != 20) {
			t.Fatal(ev)
		}
	}
	if !reflect.DeepEqual(kinds, []string{"damage", "stanceBroken", "defeated", "damage"}) ||
		len(got.Buffs) != 1 || got.Buffs[0].ID != "pursuit" || got.Buffs[0].Amount != .1 {
		t.Fatal(got.Events)
	}
}

func TestBrokenMultiplierByDamageType(t *testing.T) {
	r := fixture()
	a := r.Characters["a"]
	a.Definition.Levels[90] = Stats{Attack: 100}
	a.New = func(Build) Card {
		return testCard(func(Context, Action, int) Move {
			return Move{Apply: func(c Context) {
				c.Buff(Enemy, "pursuit", "brokenNormalVulnerability", .2, UntilStanceRestored)
				c.Hit("ordinary", "wind", 1)
				c.Hit("true", "true", 1)
				c.After(500, func(c Context) { c.Overload("scheduled", "wind", 1) })
			}, DurationMS: 500}
		})
	}
	r.Characters["a"] = a
	got, err := r.Simulate(Request{Target: TargetOptions{ToughnessMode: "broken"},
		Team: []Build{{ID: "a"}}, Actions: inputs(Light, Heavy)})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{"ordinary": 85, "true": 170, "scheduled": 75}
	for _, ev := range got.Events {
		if ev.Kind == "damage" || ev.Kind == "overload" {
			if math.Abs(ev.Value-want[ev.Name]) > 1e-8 || ev.ToughnessLoss != 0 {
				t.Fatal(ev)
			}
		}
		if ev.Kind == "stanceBroken" {
			t.Fatal(ev)
		}
	}
	if got.TotalDamage != 585 || got.Target.Toughness != 0 || !got.Target.Broken {
		t.Fatal(got)
	}
}
