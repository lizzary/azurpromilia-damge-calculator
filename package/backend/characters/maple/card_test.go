package maple_test

import (
	"math"
	"testing"

	"azurpromilia/characters/lily"
	"azurpromilia/characters/maple"
	"azurpromilia/combat"
)

func TestLightHitsAndEnergyAtEachStage(t *testing.T) {
	actions := []combat.Input{{Action: combat.Ultimate}}
	wantEnergy := 0.0
	for i, stage := range []struct {
		hits   int
		energy float64
	}{{4, .92}, {6, 1.38}, {6, 1.08}, {9, 2.1591}} {
		actions = append(actions, combat.Input{Action: combat.Light})
		result := run(t, actions...)
		hits := 0
		for _, ev := range result.Events {
			if ev.Kind == "damage" && ev.Action == combat.Light && ev.Element == "light" && ev.TimeMS == result.DurationMS {
				hits++
			}
		}
		wantEnergy += stage.energy + .5*.417
		if hits != stage.hits || math.Abs(result.Members[0].Energy-wantEnergy) > 1e-8 {
			t.Fatalf("stage %d: got %d hits and %.4f energy, want %d and %.4f", i+1, hits, result.Members[0].Energy, stage.hits, wantEnergy)
		}
	}
}

func run(t *testing.T, actions ...combat.Input) combat.Result {
	t.Helper()
	r := combat.Registry{Characters: map[string]combat.Character{"maple": maple.Character, "lily": lily.Character},
		Dummy: combat.Target{Level: 90, Defense: 950}}
	result, err := r.Simulate(combat.Request{Team: []combat.Build{{ID: "maple"}, {ID: "lily"}}, Actions: actions})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSecondCastNeedsRushAndUsesFirstCastCooldown(t *testing.T) {
	skill := combat.Input{Action: combat.Skill}
	if got := run(t, skill).Available[combat.Skill]; got.Ready || got.RemainingMS != 24000 {
		t.Fatalf("unprepared cast unlocked a follow-up: %+v", got)
	}
	prep := []combat.Input{{Action: combat.Heavy}, skill}
	if !run(t, prep...).Available[combat.Skill].Ready {
		t.Fatal("missing prepared follow-up")
	}
	result := run(t, append(prep, skill, combat.Input{Action: combat.Ultimate})...)
	if result.Available[combat.Skill].RemainingMS != 22000 || result.Marks["light"] != 4 ||
		result.Marks["wood"] != 1 || result.Members[0].Energy != 0 {
		t.Fatalf("unexpected rotation result: %+v", result)
	}
	hits := 0
	for _, ev := range result.Events {
		if ev.Kind == "damage" && ev.Name == "喵喵连击" && ev.Action == combat.Skill {
			hits++
		}
	}
	if hits != 7 {
		t.Fatalf("second stage triggered %d true hits", hits)
	}
	for _, b := range result.Buffs {
		if b.ID == "喵呜斗志·光" && b.Amount == .18 && b.Target == combat.Team {
			return
		}
	}
	t.Fatal("missing three-stack team light buff")
}

func TestFieldTicksAcrossSwitchAndGrantsOwnerLinger(t *testing.T) {
	one := 1
	actions := []combat.Input{{Action: combat.Ultimate}, {Action: combat.Switch, Slot: &one}}
	for range 20 {
		actions = append(actions, combat.Input{Action: combat.Light})
	}
	result := run(t, actions...)
	ticks := 0
	for _, ev := range result.Events {
		if ev.Kind == "damage" && ev.Name == "肉垫冲击·法阵" {
			ticks++
			if ev.Slot != 0 || ev.TimeMS != 1000+ticks*1000 {
				t.Fatalf("field tick: %+v", ev)
			}
		}
	}
	if ticks != 10 {
		t.Fatalf("got %d ticks, want 10", ticks)
	}
	remaining := 0
	for _, b := range result.Buffs {
		if b.ID == "肉垫冲击·法阵" {
			remaining++
			if b.Target != 1 || b.EndMS != 21000 {
				t.Fatalf("unexpected lingering buff: %+v", b)
			}
		}
	}
	if remaining != 1 {
		t.Fatalf("wanted only the latest occupant's lingering buff, got %d", remaining)
	}
}

func TestRushProcsPerHeavyAndExitHit(t *testing.T) {
	ally := 1
	result := run(t, combat.Input{Action: combat.Heavy}, combat.Input{Action: combat.Switch, Slot: &ally})
	if result.DurationMS != 1000 || result.Active != ally {
		t.Fatalf("switch after heavy: duration %d ms, active slot %d", result.DurationMS, result.Active)
	}
	count := map[combat.Action]int{}
	for _, e := range result.Events {
		if e.Kind == "damage" && e.Name == "喵喵连击" {
			count[e.Action]++
		}
	}
	if count[combat.Heavy] != 5 || count[combat.Exit] != 10 {
		t.Fatalf("true damage procs %v", count)
	}
}
