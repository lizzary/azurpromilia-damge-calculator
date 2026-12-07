package combat

import (
	"math"
	"reflect"
	"testing"
)

type testCard func(Context, Action, int) Move

func (f testCard) Plan(c Context, k Action, step int) Move { return f(c, k, step) }

func fixture() Registry {
	d := Definition{ID: "a", Levels: map[int]Stats{90: {Attack: 100, CritRate: .5, CritDamage: 2}}, Skills: map[string][]float64{"light": {1, 2}}}
	card := testCard(func(c Context, k Action, step int) Move {
		switch k {
		case Light:
			return Move{Name: "light", DurationMS: -1, Apply: func(c Context) { c.Hit("light", "wind", c.Ratio("light")); c.Record("step", "light", float64(step)) }}
		case Heavy:
			return Move{Name: "heavy", DurationMS: -1, Apply: func(c Context) { c.Hit("heavy", "wind", 1) }}
		case Skill:
			return Move{Name: "field", DurationMS: -1, CooldownMS: 1000, Apply: func(c Context) {
				c.Buff(Team, "field", "attackPct", 1, 1000)
				c.After(500, func(c Context) { c.Hit("tick", "wind", 1) })
				c.After(1000, func(c Context) { c.Hit("tick", "wind", 1) })
			}}
		case Ultimate:
			return Move{Name: "instant", DurationMS: 0, Apply: func(c Context) { c.Overload("overload", "wind", 1) }}
		default:
			return Move{}
		}
	})
	newCard := func(Build) Card { return card }
	r := Registry{Characters: map[string]Character{"a": {d, newCard}}, Dummy: Target{Level: 90, Defense: 950}}
	d.ID = "b"
	r.Characters["b"] = Character{d, newCard}
	return r
}
func inputs(kinds ...Action) []Input {
	out := make([]Input, len(kinds))
	for i, k := range kinds {
		out[i].Action = k
	}
	return out
}
func run(t *testing.T, r Registry, team []Build, actions []Input) Result {
	t.Helper()
	result, err := r.Simulate(Request{Team: team, Actions: actions})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestKiboSelfBuffsUseThePartnerPanel(t *testing.T) {
	r := fixture()
	r.Accessories = map[Category]map[string]Accessory{Kibos: {
		"partner": {
			Definition: Definition{Levels: map[int]Stats{90: {Attack: 200}}},
			New: func(Attachment) Card {
				return testCard(func(_ Context, _ Action, _ int) Move {
					return Move{Apply: func(c Context) {
						self := KiboTarget(c.Owner())
						c.Buff(Team, "team attack", "attackPct", .10, Permanent)
						c.Buff(Team, "partner damage", "kiboDamage", .20, Permanent)
						c.Buff(self, "self attack", "attackPct", .50, Permanent)
						c.Buff(self, "skill bonus", "kiboSkillDamage", .30, Permanent)
						c.Hit("partner skill", "wind", 1)
						c.HitAs(Light, "partner light", "wind", 1)
					}}
				})
			},
		},
	}}
	result := run(t, r, []Build{{ID: "a", Kibo: &Attachment{ID: "partner", Level: 90}}}, inputs(Kibo, Light))
	// The partner hits with 320 attack. Only its active skill gets the 30% skill bonus.
	// The character has 110 attack, 50% crit chance and 2x critical damage.
	want := map[string]float64{"partner skill": 240, "partner light": 192, "light": 82.5}
	for _, e := range result.Events {
		if e.Kind == "damage" {
			if expected, ok := want[e.Name]; !ok || math.Abs(e.Value-expected) > 1e-9 {
				t.Errorf("%s damage %g, want %g", e.Name, e.Value, expected)
			}
			delete(want, e.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing hits: %v", want)
	}
}

func TestSwitchActivatesIncomingSlotAtExit(t *testing.T) {
	r := fixture()
	addHandoff := func(id string, action Action, duration int) {
		entry := r.Characters[id]
		entry.New = func(Build) Card {
			return testCard(func(_ Context, k Action, _ int) Move {
				if k != action {
					return Move{}
				}
				return Move{DurationMS: duration, CooldownMS: 3000, Apply: func(c Context) {
					if c.Active() != 1 {
						t.Errorf("during %s active slot = %d, want 1", k, c.Active())
					}
				}}
			})
		}
		r.Characters[id] = entry
	}
	// Handoff timing takes precedence over the card's ordinary action duration.
	addHandoff("a", Exit, 2000)
	addHandoff("b", Enter, 0)
	a, b := 0, 1
	result := run(t, r, []Build{{ID: "a"}, {ID: "b"}}, []Input{
		{Action: Kibo}, {Action: Switch, Slot: &b},
		{Action: Switch, Slot: &a}, // no handoff skills in this direction
		{Action: Switch, Slot: &b}, // both skills are on cooldown
	})
	type handoff struct {
		kind     string
		move     Action
		slot, at int
	}
	var events []handoff
	for _, e := range result.Events {
		if e.Action == Enter || e.Action == Exit {
			events = append(events, handoff{e.Kind, e.Action, e.Slot, e.TimeMS})
		}
	}
	want := []handoff{{"start", Exit, a, 0}, {"action", Exit, a, 0}, {"start", Enter, b, 0}, {"action", Enter, b, 1000}}
	if !reflect.DeepEqual(events, want) || result.DurationMS != 1000 || result.Active != b {
		t.Fatalf("handoffs %+v, duration %d ms, active slot %d", events, result.DurationMS, result.Active)
	}
}

func TestExactTimelineAndIndependentSources(t *testing.T) {
	r := fixture()
	slot := 1
	actions := append(inputs(Skill), Input{Action: Switch, Slot: &slot})
	actions = append(actions, inputs(Light, Kibo, Light)...)
	result := run(t, r, []Build{{ID: "a"}, {ID: "b"}}, actions)
	if result.DurationMS != 2000 || result.TotalDamage != 450 || result.DPS != 225 {
		t.Fatalf("unexpected totals %+v", result)
	}
	var steps, ticks []float64
	for _, ev := range result.Events {
		switch ev.Kind {
		case "step":
			steps = append(steps, ev.Value)
		case "damage":
			if ev.Name == "tick" {
				if ev.Slot != 0 {
					t.Fatal(ev)
				}
				ticks = append(ticks, ev.Value)
			}
		}
	}
	if !reflect.DeepEqual(steps, []float64{1, 2}) || !reflect.DeepEqual(ticks, []float64{150, 75}) {
		t.Fatalf("steps %v, ticks %v", steps, ticks)
	}
	if result.Members[0].Damage != 225 || result.Members[1].Damage != 225 || len(result.Buffs) != 0 {
		t.Fatal(result)
	}
}
func TestAvailabilityComboAndNoTail(t *testing.T) {
	r := fixture()
	team := []Build{{ID: "a", Skills: map[string]int{"light": 2}}}
	result := run(t, r, team, inputs(Skill))
	if result.Available[Skill].RemainingMS != 1000 || result.TotalDamage != 0 || result.Buffs[0].EndMS != 2000 {
		t.Fatal(result)
	}
	result = run(t, r, team, inputs(Skill, Light, Heavy, Light, Skill))
	var steps []float64
	for _, e := range result.Events {
		if e.Kind == "step" {
			steps = append(steps, e.Value)
		}
	}
	if !reflect.DeepEqual(steps, []float64{1, 1}) {
		t.Fatal(steps)
	}
	if _, err := r.Simulate(Request{Team: team, Actions: inputs(Skill, Light, Skill)}); err == nil {
		t.Fatal("accepted early recast")
	}
	result = run(t, r, team, inputs(Ultimate))
	if result.DurationMS != 0 || result.TotalDamage != 50 || result.DPS != 0 {
		t.Fatal(result)
	}
}

type testAccessory struct{ category Category }

func (g testAccessory) Equip(c Context, _ Build) {
	if g.category == Items && c.SetCount("test") == 2 {
		c.Buff(c.Owner(), "two piece", "damage", .5, 2000)
	}
}
func (g testAccessory) Plan(_ Context, k Action, _ int) Move {
	if g.category == Kibos && k == Kibo {
		return Move{DurationMS: 3000, CooldownMS: 999, Apply: func(c Context) { c.Buff(c.Owner(), "partner", "attack", c.Ratio("active"), 2000) }}
	}
	return Move{}
}
func (g testAccessory) OnEvent(c Context, e Event) {
	if g.category == Spirits && e.Kind == "action" && e.Action == Kibo && e.Slot == c.Owner() {
		c.Record("observed", "partner", 1)
	}
}
func TestAccessoryLoadingEffectsAndSelection(t *testing.T) {
	r := fixture()
	r.Accessories = map[Category]map[string]Accessory{}
	for _, cat := range []Category{Items, Spirits, Kibos} {
		level := 10
		panel := Stats{}
		if cat == Items {
			level = 15
			panel.Attack = 10
		}
		d := Definition{ID: "demo", Levels: map[int]Stats{level: panel}, Skills: map[string][]float64{"active": {3, 5}}}
		r.Accessories[cat] = map[string]Accessory{"demo": {Definition: d, Set: "test", New: func(Attachment) Card { return testAccessory{cat} }}}
	}
	b := Build{ID: "a", Kibo: &Attachment{ID: "demo", Level: 10, Skills: map[string]int{"active": 2}}, Items: []Attachment{{ID: "demo"}, {ID: "demo"}}, Spirit: &Attachment{ID: "demo", Level: 10}}
	result := run(t, r, []Build{b}, inputs(Kibo, Kibo, Light))
	if result.DurationMS != 500 || math.Abs(result.TotalDamage-125*.5*1.5*1.5) > 1e-9 {
		t.Fatal(result)
	}
	n := 0
	for _, e := range result.Events {
		if e.Kind == "observed" {
			n++
		}
	}
	if n != 2 {
		t.Fatal("spirit listener count", n)
	}
	b.Items[0].Level = 1
	if _, err := r.Simulate(Request{Team: []Build{b}}); err == nil {
		t.Fatal("invalid enhancement accepted")
	}
}

func TestLightMarksWaitForNextHitAndUseApplierPanel(t *testing.T) {
	r := fixture()
	a := r.Characters["a"]
	a.New = func(Build) Card {
		return testCard(func(_ Context, k Action, _ int) Move {
			switch k {
			case Skill:
				return Move{Name: "marks", Apply: func(c Context) { c.AddMarks("light", 7) }}
			case Heavy:
				return Move{Name: "hold", DurationMS: 7000, Apply: func(Context) {}}
			}
			return Move{}
		})
	}
	r.Characters["a"] = a
	slot := 1
	actions := inputs(Skill, Heavy)
	result := run(t, r, []Build{{ID: "a"}, {ID: "b"}}, actions)
	if result.TotalDamage != 0 || result.Marks["light"] != 5 {
		t.Fatal(result)
	}
	actions = append(actions, Input{Action: Switch, Slot: &slot}, Input{Action: Light}, Input{Action: Light})
	result = run(t, r, []Build{{ID: "a"}, {ID: "b"}}, actions)
	count := 0
	for _, e := range result.Events {
		if e.Kind == "overload" {
			count++
			if e.TimeMS != 7500 || e.Slot != 0 {
				t.Fatal(e)
			}
		}
	}
	if count != 5 {
		t.Fatalf("got %d mark procs", count)
	}
}

func TestBuildAndTimelineValidation(t *testing.T) {
	r := fixture()
	for _, req := range []Request{
		{}, {Team: []Build{{ID: "a"}, {ID: "b"}, {ID: "a"}, {ID: "b"}}},
		{Team: []Build{{ID: "b"}, {ID: "b"}}}, {Team: []Build{{ID: "b", Level: 17}}},
		{Team: []Build{{ID: "a", Tuning: 1}}}, {Team: []Build{{ID: "a", Skills: map[string]int{"light": 3}}}},
		{Team: []Build{{ID: "a", Kibo: &Attachment{ID: "unknown"}}}},
		{Team: []Build{{ID: "a"}}, Actions: inputs(Enter)}, {Team: []Build{{ID: "a"}}, Actions: inputs(Switch)},
	} {
		if _, err := r.Simulate(req); err == nil {
			t.Fatalf("accepted invalid request %+v", req)
		}
	}
}
