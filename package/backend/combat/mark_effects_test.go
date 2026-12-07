package combat

import (
	"math"
	"testing"
)

func TestLightElementAndLightInputScaleIndependently(t *testing.T) {
	r := fixture()
	a := r.Characters["a"]
	a.New = func(Build) Card {
		return testCard(func(_ Context, k Action, step int) Move {
			return Move{Apply: func(c Context) {
				switch k {
				case Skill:
					c.Buff(Team, "光属性加成", "lightDamage", .2, Permanent)
					c.Buff(Team, "轻击加成", "normalDamage", .3, Permanent)
				case Light:
					c.Hit("风", "wind", 1)
					c.Hit("光", "light", 1)
				case Heavy:
					c.Hit("光", "light", 1)
				}
			}}
		})
	}
	r.Characters["a"] = a
	got := run(t, r, []Build{{ID: "a"}}, inputs(Skill, Light, Heavy))
	// Each unmodified hit is 75. The light-element light attack gets both multipliers.
	want := 75 * (1.3 + 1.2*1.3 + 1.2)
	if math.Abs(got.TotalDamage-want) > 1e-8 {
		t.Fatalf("total %v, want %v", got.TotalDamage, want)
	}
}

func TestFireMarksChangePartyAttackAndBurnAfterSwitch(t *testing.T) {
	r := fixture()
	a := r.Characters["a"]
	a.New = func(Build) Card {
		return testCard(func(_ Context, k Action, _ int) Move {
			switch k {
			case Skill:
				return Move{Apply: func(c Context) {
					c.AddMarks("fire", 2)
					if attack := c.Stat(1, "attack"); attack != 101 {
						t.Errorf("party attack with two marks = %v, want 101", attack)
					}
					c.ConsumeMarks("fire", 5)
				}}
			}
			return Move{}
		})
	}
	r.Characters["a"] = a
	next := 1
	actions := append(inputs(Skill), Input{Action: Switch, Slot: &next})
	for range 7 {
		actions = append(actions, Input{Action: Heavy})
	}
	got := run(t, r, []Build{{ID: "a"}, {ID: "b"}}, actions)
	ticks := 0
	for _, ev := range got.Events {
		if ev.Kind == "overload" {
			ticks++
			if ev.TimeMS != ticks*1000 || ev.Slot != 0 || ev.Value != 10 {
				t.Fatalf("burn tick %d: %+v", ticks, ev)
			}
		}
	}
	if ticks != 6 || got.Members[0].Damage != 60 || got.Marks["fire"] != 0 {
		t.Fatalf("%d burn ticks, %v caster damage, %v marks", ticks, got.Members[0].Damage, got.Marks)
	}
}
